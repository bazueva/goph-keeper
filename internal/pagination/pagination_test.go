package pagination

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewPagination(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                string
		currentPage         uint32
		perPage             uint32
		expectedCurrentPage uint32
		expectedPerPage     uint32
		expectedOffset      uint64
	}{
		{
			name:                "default values",
			expectedCurrentPage: 1,
			expectedPerPage:     20,
			expectedOffset:      0,
		},
		{
			name:                "default current page",
			perPage:             10,
			expectedCurrentPage: 1,
			expectedPerPage:     10,
			expectedOffset:      0,
		},
		{
			name:                "default per page",
			currentPage:         3,
			expectedCurrentPage: 3,
			expectedPerPage:     20,
			expectedOffset:      40,
		},
		{
			name:                "custom values",
			currentPage:         3,
			perPage:             10,
			expectedCurrentPage: 3,
			expectedPerPage:     10,
			expectedOffset:      20,
		},
		{
			name:                "maximum per page",
			currentPage:         2,
			perPage:             50,
			expectedCurrentPage: 2,
			expectedPerPage:     50,
			expectedOffset:      50,
		},
		{
			name:                "per page exceeds maximum",
			currentPage:         2,
			perPage:             100,
			expectedCurrentPage: 2,
			expectedPerPage:     50,
			expectedOffset:      50,
		},
		{
			name:                "minimum per page",
			currentPage:         5,
			perPage:             1,
			expectedCurrentPage: 5,
			expectedPerPage:     1,
			expectedOffset:      4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pagination := NewPagination(
				tt.currentPage,
				tt.perPage,
			)

			require.Equal(
				t,
				tt.expectedCurrentPage,
				pagination.CurrentPage(),
			)
			require.Equal(t, tt.expectedPerPage, pagination.PerPage())
			require.Equal(t, tt.expectedOffset, pagination.Offset())
			require.Zero(t, pagination.TotalItems())
			require.Zero(t, pagination.TotalPages())
		})
	}
}

func TestPagination_TotalPages(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		perPage       uint32
		totalItems    uint64
		expectedPages uint64
	}{
		{
			name:    "empty result",
			perPage: 20,
		},
		{
			name:          "less than one page",
			perPage:       20,
			totalItems:    5,
			expectedPages: 1,
		},
		{
			name:          "one full page",
			perPage:       20,
			totalItems:    20,
			expectedPages: 1,
		},
		{
			name:          "multiple full pages",
			perPage:       20,
			totalItems:    40,
			expectedPages: 2,
		},
		{
			name:          "multiple pages with remainder",
			perPage:       20,
			totalItems:    45,
			expectedPages: 3,
		},
		{
			name:          "single item per page",
			perPage:       1,
			totalItems:    10,
			expectedPages: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pagination := NewPagination(1, tt.perPage)

			pagination.SetTotalItems(tt.totalItems)

			require.Equal(t, tt.totalItems, pagination.TotalItems())
			require.Equal(t, tt.expectedPages, pagination.TotalPages())
		})
	}
}
