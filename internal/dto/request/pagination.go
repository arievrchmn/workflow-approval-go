package request

import "strings"

type PaginationRequest struct {
	Page   int    `query:"page" validate:"omitempty,number,min=1"`
	Limit  int    `query:"limit" validate:"omitempty,number,min=1,max=100"`
	Search string `query:"search" validate:"omitempty,max=50"`
}

func (p *PaginationRequest) Normalize() {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.Limit <= 0 {
		p.Limit = 10
	}
	if p.Limit > 100 {
		p.Limit = 100
	}
	p.Search = strings.TrimSpace(p.Search)
}
