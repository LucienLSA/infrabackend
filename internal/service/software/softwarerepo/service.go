package softwarerepo

import (
	"context"
	"strings"
	"time"

	dom "aidoc-backend/internal/domain/software/softwarerepo"
	"aidoc-backend/internal/pkg/database"
	repo "aidoc-backend/internal/repo/software/softwarerepo"
)

type Service struct{ r *repo.Repository }

func NewService(db *database.Client) *Service { return &Service{r: repo.NewRepository(db.DB())} }

func (s *Service) List(ctx context.Context, a dom.ListArgs) ([]dom.Package, int64, error) {
	f := repo.ListFilter{NameLike: a.Name, Version: a.Version, Arch: a.Arch, OS: a.OS}
	models, total, err := s.r.List(ctx, f, a.Page, a.PageSize, a.SortBy, a.Order)
	if err != nil {
		return nil, 0, err
	}
	out := make([]dom.Package, 0, len(models))
	for _, m := range models {
		out = append(out, dom.Package{
			ID: m.ID, Name: m.Name, Version: m.Version, Arch: m.Arch, OS: m.OS,
			SizeBytes: m.SizeBytes, RepoAbsPath: m.RepoAbsPath,
			CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
		})
	}
	return out, total, nil
}

func (s *Service) Register(ctx context.Context, in dom.RegisterInput) (*dom.RegisterResult, string, error) {
	name := strings.TrimSpace(in.Name)
	version := strings.TrimSpace(in.Version)
	arch := strings.TrimSpace(in.Arch)
	osName := strings.TrimSpace(in.OS)
	size := in.SizeBytes
	now := time.Now()
	m := &repo.PackageModel{
		Name:        name,
		Version:     version,
		Arch:        arch,
		OS:          osName,
		SizeBytes:   size,
		RepoAbsPath: in.RepoAbsPath,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.r.Create(ctx, m); err != nil {
		return nil, "创建记录失败", err
	}
	return &dom.RegisterResult{ID: m.ID, Name: m.Name}, "", nil
}

func (s *Service) Update(ctx context.Context, id uint64, fields map[string]any) (dom.Package, error) {
	if len(fields) == 0 {
		m, err := s.r.FindByID(ctx, id)
		if err != nil {
			return dom.Package{}, err
		}
		return dom.Package{ID: m.ID, Name: m.Name, Version: m.Version, Arch: m.Arch, OS: m.OS, SizeBytes: m.SizeBytes, RepoAbsPath: m.RepoAbsPath, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt}, nil
	}
	m, err := s.r.UpdateFields(ctx, id, fields)
	if err != nil {
		return dom.Package{}, err
	}
	return dom.Package{ID: m.ID, Name: m.Name, Version: m.Version, Arch: m.Arch, OS: m.OS, SizeBytes: m.SizeBytes, RepoAbsPath: m.RepoAbsPath, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt}, nil
}

func (s *Service) Delete(ctx context.Context, id uint64) (dom.Package, error) {
	m, err := s.r.DeleteByID(ctx, id)
	if err != nil {
		return dom.Package{}, err
	}
	return dom.Package{ID: m.ID, Name: m.Name, Version: m.Version, Arch: m.Arch, OS: m.OS, SizeBytes: m.SizeBytes, RepoAbsPath: m.RepoAbsPath, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt}, nil
}

func itoaU(v uint64) string {
	// 避免引入 strconv，复用简易实现
	b := []byte{}
	if v == 0 {
		return "0"
	}
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	return string(b)
}
