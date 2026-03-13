package softwarerepo

import "time"

type Package struct {
	ID          uint64    `json:"id"`
	Name        string    `json:"name"`
	Version     string    `json:"version"`
	Arch        string    `json:"arch"`
	OS          string    `json:"os"`
	SizeBytes   uint64    `json:"size_bytes"`
	RepoAbsPath string    `json:"repo_abs_path"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ListArgs struct {
	Page     int
	PageSize int
	Name     string
	Version  string
	Arch     string
	OS       string
	SortBy   string
	Order    string
}

type RegisterInput struct {
	Name        string
	Version     string
	Arch        string
	OS          string
	RepoAbsPath string
	SizeBytes   uint64
}

type RegisterResult struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type DeleteResult struct {
	ID          uint64 `json:"id"`
	Deleted     bool   `json:"deleted"`
	FileDeleted bool   `json:"file_deleted"`
}
