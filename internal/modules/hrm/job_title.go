package hrm

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// JobTitles lists every job title, inactive ones included.
func (s *Service) JobTitles(ctx context.Context) ([]JobTitle, error) {
	rows, err := store.ListJobTitles.Run(ctx)
	out := make([]JobTitle, len(rows))
	for i, r := range rows {
		out[i] = JobTitle{ID: r.ID, JobTitleInput: JobTitleInput{Name: r.Name, Active: r.Active}}
	}
	return out, err
}

// SaveJobTitle creates a job title (id 0) or replaces one. Titles are tenant-wide.
func (s *Service) SaveJobTitle(ctx context.Context, id int64, in JobTitleInput) (int64, error) {
	if err := s.d.IAM.RequireTenantWide(ctx, "hrm", PermJobTitleManage); err != nil {
		return 0, err
	}
	err := platform.InTx(ctx, func(ctx context.Context) error {
		var err error
		if id == 0 {
			id, err = store.CreateJobTitle.Run(ctx, store.CreateJobTitleParams{Name: in.Name, Active: in.Active})
		} else {
			var n int64
			n, err = store.UpdateJobTitle.Run(ctx, store.UpdateJobTitleParams{ID: id, Name: in.Name, Active: in.Active})
			if err == nil && n == 0 {
				return platform.ErrNotFound
			}
		}
		if err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, "hrm.job_title_saved", map[string]any{"id": id, "name": in.Name, "active": in.Active})
	})
	return id, err
}

// checkJobTitle refuses a title no longer in use, unless the employee already has it.
func checkJobTitle(ctx context.Context, old pgtype.Int8, id *int64) error {
	if id == nil || (old.Valid && old.Int64 == *id) {
		return nil
	}
	t, err := store.GetJobTitle.Run(ctx, *id)
	if errors.Is(err, pgx.ErrNoRows) {
		return platform.ErrNotFound
	}
	if err == nil && !t.Active {
		return ErrJobTitleInactive
	}
	return err
}

// jobTitleName is the title's name for the audit, null without one.
func jobTitleName(ctx context.Context, id pgtype.Int8) (*string, error) {
	if !id.Valid {
		return nil, nil
	}
	t, err := store.GetJobTitle.Run(ctx, id.Int64)
	return &t.Name, err
}
