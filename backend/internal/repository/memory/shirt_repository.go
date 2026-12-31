package memory

import (
	"context"
	"haxball-kits/internal/domain"
	"haxball-kits/internal/repository"
	"slices"
	"sort"
	"strings"
)

type ShirtRepository struct {
	shirts    []domain.Shirt
	maxShirts int
}

func NewShirtRepository() repository.ShirtRepository {
	return NewShirtRepositoryWithMaxShirts(repository.MaxShirts)
}

func NewShirtRepositoryWithMaxShirts(maxShirts int) repository.ShirtRepository {
	return &ShirtRepository{maxShirts: maxShirts}
}

func (r *ShirtRepository) List(_ context.Context, page, pageSize int) ([]domain.Shirt, error) {
	start := (page - 1) * pageSize
	end := min(start+pageSize, len(r.shirts))

	if start >= len(r.shirts) {
		return []domain.Shirt{}, nil
	}

	shirts := slices.Clone(r.shirts[start:end])
	for i := range shirts {
		shirts[i] = shirts[i].Clone()
	}
	return shirts, nil
}

func (r *ShirtRepository) Create(_ context.Context, s domain.Shirt) error {
	i := slices.IndexFunc(r.shirts, func(s1 domain.Shirt) bool { return s1.ID == s.ID })

	if i != -1 {
		return repository.ErrAlreadyExists
	}
	if len(r.shirts) >= r.maxShirts {
		return repository.ErrCapacityExceeded
	}

	i = sort.Search(len(r.shirts), func(i int) bool {
		return shirtsInOrder(s, r.shirts[i])
	})

	r.shirts = slices.Insert(r.shirts, i, s)
	return nil
}

func (r *ShirtRepository) Total(_ context.Context) (int, error) {
	return len(r.shirts), nil
}

func (r *ShirtRepository) Get(_ context.Context, id string) (domain.Shirt, error) {
	i := slices.IndexFunc(r.shirts, func(s domain.Shirt) bool { return s.ID == id })

	if i == -1 {
		return domain.Shirt{}, repository.ErrNotFound
	}

	return r.shirts[i].Clone(), nil
}

func (r *ShirtRepository) DeleteOwned(_ context.Context, id, ownerTokenHash string) error {
	i := slices.IndexFunc(r.shirts, func(s domain.Shirt) bool { return s.ID == id })

	if i == -1 {
		return repository.ErrNotFound
	}
	if !r.shirts[i].OwnedBy(ownerTokenHash) {
		return repository.ErrNotOwner
	}

	r.shirts = slices.Delete(r.shirts, i, i+1)
	return nil
}

func shirtsInOrder(a, b domain.Shirt) bool {
	cmpTimes := a.CreatedAt.Compare(b.CreatedAt)
	cmpNames := strings.Compare(a.Name, b.Name)
	cmpIDs := strings.Compare(a.ID, b.ID)
	return (cmpTimes > 0 || (cmpTimes == 0 && cmpNames < 0) || (cmpTimes == 0 && cmpNames == 0 && cmpIDs < 0))
}
