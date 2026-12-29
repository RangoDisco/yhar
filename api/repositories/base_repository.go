package repositories

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

type QueryFilter struct {
	Key   string
	Value any
}

type Scope = func(*gorm.DB) *gorm.DB

type BaseRepository[T any] struct {
	Db    *gorm.DB
	Table string
}

func (r *BaseRepository[T]) preload(db *gorm.DB, preloads []string) *gorm.DB {
	for _, p := range preloads {
		db = db.Preload(p)
	}
	return db
}

func (r *BaseRepository[T]) Persist(ctx context.Context, model *T) error {
	return gorm.G[T](r.Db).Create(ctx, model)
}

func (r *BaseRepository[T]) FindOneByID(ctx context.Context, id int64, preloads ...string) (*T, error) {
	var res T
	query := r.preload(r.Db.WithContext(ctx).Session(&gorm.Session{}), preloads)
	err := query.Where("id = ?", id).First(&res).Error
	if err != nil {
		return nil, err
	}

	return &res, nil
}

func (r *BaseRepository[T]) FindOneBy(ctx context.Context, filters []QueryFilter, preloads ...string) (*T, error) {
	var res T
	query := r.preload(r.Db.WithContext(ctx).Session(&gorm.Session{}), preloads)
	for _, f := range filters {
		if f.Value == nil {
			query = query.Where(fmt.Sprintf("%s IS null", f.Key))
		} else {
			query = query.Where(fmt.Sprintf("%s = ?", f.Key), f.Value)
		}
	}

	err := query.First(&res).Error
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *BaseRepository[T]) FindByIDs(ctx context.Context, ids []int64) ([]T, error) {
	var models []T
	err := r.Db.WithContext(ctx).Where("id IN ?", ids).Find(&models).Error
	if err != nil {
		return nil, err
	}

	return models, nil
}

func (r *BaseRepository[T]) Update(ctx context.Context, id int64, fields map[string]any) error {
	_, err := gorm.G[map[string]any](r.Db).Table(r.Table).Where("id = ?", id).Updates(ctx, fields)
	return err
}

// UpdateRelation I dont really like the pattern, TODO: refactor
func (r *BaseRepository[T]) UpdateRelation(ctx context.Context, model *T, id int64, fields map[string]any, name string, values any) error {
	return r.Db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := &BaseRepository[T]{Db: tx, Table: r.Table}
		if len(fields) > 0 {
			err := repo.Update(ctx, id, fields)
			if err != nil {
				return err
			}
		}

		return tx.Model(model).Omit(name + ".*").Association(name).Replace(values)
	})
}

func (r *BaseRepository[T]) Delete(ctx context.Context, id int64) error {
	_, err := gorm.G[T](r.Db).Where("id = ?", id).Delete(ctx)
	return err
}
