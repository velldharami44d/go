package main

import (
	"context"
	"sync"
)

type Repository struct {
	ID   int64
	Name string
}

type ListOptions struct {
	Page    int
	PerPage int
}

type RepositoryListByAuthenticatedUserOptions struct {
	ListOptions
}

type Response struct {
	NextPage int
}

type RepositoriesService struct {
	mu    sync.Mutex
	Repos []Repository
}

func (s *RepositoriesService) ListByAuthenticatedUser(ctx context.Context, opts *RepositoryListByAuthenticatedUserOptions) ([]*Repository, *Response, error) {
	var localOpts RepositoryListByAuthenticatedUserOptions
	if opts != nil {
		localOpts = *opts
	}

	// Simulate API call using localOpts
	s.mu.Lock()
	defer s.mu.Unlock()

	start := (localOpts.Page - 1) * localOpts.PerPage
	if start < 0 {
		start = 0
	}
	end := start + localOpts.PerPage
	if end > len(s.Repos) {
		end = len(s.Repos)
	}
	if start >= len(s.Repos) {
		return nil, &Response{NextPage: 0}, nil
	}

	var result []*Repository
	for i := start; i < end; i++ {
		result = append(result, &s.Repos[i])
	}

	nextPage := 0
	if end < len(s.Repos) {
		nextPage = localOpts.Page + 1
	}

	return result, &Response{NextPage: nextPage}, nil
}
