package main

import (
	"context"
	"sync"
	"testing"
)

func TestListByAuthenticatedUser_ConcurrentPagination(t *testing.T) {
	service := &RepositoriesService{
		Repos: []Repository{
			{ID: 1, Name: "repo1"},
			{ID: 2, Name: "repo2"},
			{ID: 3, Name: "repo3"},
			{ID: 4, Name: "repo4"},
		},
	}

	opts := &RepositoryListByAuthenticatedUserOptions{
		ListOptions: ListOptions{
			Page:    1,
			PerPage: 2,
		},
	}

	var wg sync.WaitGroup
	const concurrency = 10

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Call concurrently with the same options pointer
			_, _, err := service.ListByAuthenticatedUser(context.Background(), opts)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}

	wg.Wait()
}
