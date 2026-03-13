package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/database"
	mysqlDriver "github.com/go-sql-driver/mysql"
)

func main() {
	cfg := config.MustLoad("")
	dbClient, err := database.NewClient(cfg.Database)
	if err != nil {
		return
	}
	defer dbClient.Close()

	sqlDB, err := dbClient.DB().DB()
	if err != nil {
		return
	}

	// show databases first
	fmt.Println("Databases:")
	if rows, err := sqlDB.Query("SHOW DATABASES"); err == nil {
		defer rows.Close()
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err == nil {
				fmt.Println("-", name)
			}
		}
	}

	// then output config info and prompt
	if parsed, err := mysqlDriver.ParseDSN(cfg.Database.DSN); err == nil {
		fmt.Println("Database:")
		fmt.Println("- user:", parsed.User)
		fmt.Println("- host:", parsed.Addr)
		fmt.Println("- name:", parsed.DBName)
		fmt.Println("- dsn:", parsed.FormatDSN())
		fmt.Println("Choose: [1] view [2] delete [3] exit")
		var choice string
		fmt.Print("> ")
		fmt.Scanln(&choice)
		choice = strings.TrimSpace(strings.ToLower(choice))
		if choice == "2" || choice == "delete" {
			dropDatabase(parsed)
			fmt.Println("Database dropped")
			return
		}
		if choice == "3" || choice == "exit" {
			return
		}
	}

	// prompt rows per table (default 10 on Enter)
	limit := 10
	fmt.Print("Rows per table (Enter for 10): ")
	r := bufio.NewReader(os.Stdin)
	line, _ := r.ReadString('\n')
	line = strings.TrimSpace(line)
	if line != "" {
		if v, err := strconv.Atoi(line); err == nil && v > 0 {
			limit = v
		}
	}

	outDir := filepath.Join("logs", "dbdump")
	_ = os.MkdirAll(outDir, 0o755)
	logPath := filepath.Join(outDir, fmt.Sprintf("aidoc-db-dump-%d.log", time.Now().Unix()))
	f, err := os.Create(logPath)
	if err != nil {
		return
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	defer w.Flush()

	// list tables
	tables, err := queryTables(sqlDB)
	if err != nil {
		return
	}
	fmt.Println("Tables:")
	for _, t := range tables {
		fmt.Println("-", t)
	}
	for _, t := range tables {
		writeLine(w, fmt.Sprintf("# TABLE: %s", t))
		// columns
		cols, err := queryColumns(sqlDB, t)
		if err == nil {
			writeLine(w, "## COLUMNS:")
			for _, c := range cols {
				writeLine(w, fmt.Sprintf("- %s %s null=%s key=%s extra=%s", c.name, c.typ, c.nullable, c.key, c.extra))
			}
		}
		// first N rows
		rows, err := queryRows(sqlDB, t, limit)
		if err == nil {
			writeLine(w, fmt.Sprintf("## ROWS (first %d):", limit))
			for _, r := range rows {
				writeLine(w, r)
			}
		}
		writeLine(w, "")
	}

	// print output path and a short preview
	fmt.Println("DB dump saved to:", logPath)
	// configurable preview lines via env: AIDOC_DBDUMP_PREVIEW_LINES (default 50, 0 to skip)
	preview := 50
	if v := os.Getenv("AIDOC_DBDUMP_PREVIEW_LINES"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			preview = n
		}
	}
	if preview > 0 {
		fmt.Printf("Preview first %d lines:\n", preview)
		_ = previewFile(logPath, preview)
	} else {
		fmt.Println("Preview skipped (AIDOC_DBDUMP_PREVIEW_LINES=0)")
	}
	// helpful view commands
	fmt.Println("Windows (PowerShell): type \"" + logPath + "\" | more")
	fmt.Println("Linux/macOS: less \"" + logPath + "\"")
}

func writeLine(w *bufio.Writer, s string) { _, _ = w.WriteString(s + "\n") }

func previewFile(path string, maxLines int) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	lines := 0
	for scanner.Scan() {
		fmt.Println(scanner.Text())
		lines++
		if lines >= maxLines {
			break
		}
	}
	return scanner.Err()
}

func dropDatabase(parsed *mysqlDriver.Config) {
	name := parsed.DBName
	parsed.DBName = ""
	dsn := parsed.FormatDSN()
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println("open error:", err)
		return
	}
	defer db.Close()
	_, err = db.Exec("DROP DATABASE IF EXISTS `" + strings.ReplaceAll(name, "`", "``") + "`")
	if err != nil {
		fmt.Println("drop error:", err)
	}
}

func queryTables(db *sql.DB) ([]string, error) {
	rows, err := db.Query("SELECT table_name FROM information_schema.tables WHERE table_schema = DATABASE() ORDER BY table_name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

type columnInfo struct{ name, typ, nullable, key, extra string }

func queryColumns(db *sql.DB, table string) ([]columnInfo, error) {
	q := "SELECT column_name, column_type, is_nullable, column_key, extra FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? ORDER BY ordinal_position"
	rows, err := db.Query(q, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []columnInfo{}
	for rows.Next() {
		var c columnInfo
		if err := rows.Scan(&c.name, &c.typ, &c.nullable, &c.key, &c.extra); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func queryRows(db *sql.DB, table string, limit int) ([]string, error) {
	stmt := fmt.Sprintf("SELECT * FROM `%s` LIMIT %d", strings.ReplaceAll(table, "`", "``"), limit)
	rows, err := db.Query(stmt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := []string{}
	for rows.Next() {
		vals := make([]sql.RawBytes, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		// format row as key=value pairs
		parts := make([]string, len(cols))
		for i, c := range cols {
			v := vals[i]
			parts[i] = fmt.Sprintf("%s=%s", c, string(v))
		}
		out = append(out, strings.Join(parts, ", "))
	}
	return out, rows.Err()
}
