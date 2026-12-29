package pagination

const (
	defaultPage    = 1
	defaultPerPage = 20
	maxPerPage     = 50
)

// Pagination Пагинация.
type Pagination struct {
	currentPage uint32
	perPage     uint32
	totalItems  uint64
}

// NewPagination создаёт пагинацию.
func NewPagination(currentPage, perPage uint32) *Pagination {
	if currentPage == 0 {
		currentPage = defaultPage
	}

	if perPage == 0 {
		perPage = defaultPerPage
	}

	if perPage > maxPerPage {
		perPage = maxPerPage
	}

	return &Pagination{
		currentPage: currentPage,
		perPage:     perPage,
	}
}

// CurrentPage номер текущей страницы.
func (p *Pagination) CurrentPage() uint32 {
	return p.currentPage
}

// PerPage количество записей на странице.
func (p *Pagination) PerPage() uint32 {
	return p.perPage
}

// Offset количество записей, которые необходимо пропустить.
func (p *Pagination) Offset() uint64 {
	return uint64(p.currentPage-1) * uint64(p.perPage)
}

// SetTotalItems устанавливает общее количество записей.
func (p *Pagination) SetTotalItems(totalItems uint64) {
	p.totalItems = totalItems
}

// TotalItems общее количество записей.
func (p *Pagination) TotalItems() uint64 {
	return p.totalItems
}

// TotalPages общее количество страниц.
func (p *Pagination) TotalPages() uint64 {
	perPage := uint64(p.perPage)

	totalPages := p.totalItems / perPage
	if p.totalItems%perPage != 0 {
		totalPages++
	}

	return totalPages
}
