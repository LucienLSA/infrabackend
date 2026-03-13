package migrator

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	pathpkg "path"
	"sort"
	"strings"
	"time"

	"aidoc-backend/internal/pkg/config"

	"gorm.io/gorm"
)

type autoEntry struct {
	name   string
	models []any
}

type sqlSetEntry struct {
	name string
	fsys fs.FS
	dir  string
}

// SchemaMigration 记录 SQL 集执行的版本与校验信息。
type SchemaMigration struct {
	ID        int       `gorm:"column:id;primaryKey;autoIncrement"`
	Module    string    `gorm:"column:module;size:128;index"`
	Version   string    `gorm:"column:version;size:191;index"`
	Checksum  string    `gorm:"column:checksum;size:64"`
	AppliedAt time.Time `gorm:"column:applied_at;precision:3"`
}

func (SchemaMigration) TableName() string { return "schema_migrations" }

var autoEntries []autoEntry
var sqlEntries []sqlSetEntry

// RegisterAutoMigrate 注册模型以参与自动迁移。
func RegisterAutoMigrate(name string, models ...any) {
	autoEntries = append(autoEntries, autoEntry{name: name, models: models})
}

// RegisterSQLSet 注册按包嵌入的 SQL 集用于复杂迁移。
func RegisterSQLSet(name string, fsys fs.FS, dir string) {
	sqlEntries = append(sqlEntries, sqlSetEntry{name: name, fsys: fsys, dir: dir})
}

// ApplyAll 执行自动迁移与 SQL 集（按需启用）。
func ApplyAll(db *gorm.DB, cfg *config.Config) error {
	if db == nil || cfg == nil {
		return nil
	}
	if !cfg.Database.AutoMigrate {
		return nil
	}
	if err := db.AutoMigrate(&SchemaMigration{}); err != nil {
		return err
	}
	for _, e := range autoEntries {
		if err := db.AutoMigrate(e.models...); err != nil {
			return err
		}
		for _, m := range e.models {
			logModelSchema(db, m)
		}
	}
	for _, s := range sqlEntries {
		if err := applySQLSet(db, s); err != nil {
			return err
		}
	}
	return nil
}

func applySQLSet(db *gorm.DB, s sqlSetEntry) error {
	entries, err := fs.ReadDir(s.fsys, s.dir)
	if err != nil {
		return nil
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(strings.ToLower(name), ".sql") {
			files = append(files, pathpkg.Join(s.dir, name))
		}
	}
	sort.Strings(files)
	for _, p := range files {
		b, readErr := fs.ReadFile(s.fsys, p)
		if readErr != nil {
			return readErr
		}
		ver := pathpkg.Base(p)
		sum := sha256.Sum256(b)
		hexSum := hex.EncodeToString(sum[:])
		var count int64
		if err := db.Model(&SchemaMigration{}).
			Where("module = ? AND version = ?", s.name, ver).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		if err := db.Exec(string(b)).Error; err != nil {
			return err
		}
		fmt.Println("Applied SQL:", s.name, p)
		rec := &SchemaMigration{Module: s.name, Version: ver, Checksum: hexSum, AppliedAt: time.Now()}
		if err := db.Create(rec).Error; err != nil {
			return err
		}
	}
	return nil
}

func logModelSchema(db *gorm.DB, model any) {
	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(model); err == nil && stmt.Schema != nil {
		table := stmt.Schema.Table
		fmt.Println("Migrated table:", table)
		cols, err := db.Migrator().ColumnTypes(model)
		if err == nil {
			for _, c := range cols {
				name := c.Name()
				dtype := c.DatabaseTypeName()
				length, _ := c.Length()
				nullable, _ := c.Nullable()
				def, _ := c.DefaultValue()
				fmt.Println("-", name, dtype, fmtLen(length), "null=", nullable, "default=", def)
			}
		}
	}
}

func fmtLen(n int64) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprintf("(%d)", n)
}
