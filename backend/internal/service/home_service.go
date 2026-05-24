package service

import (
	"context"

	dtoresponse "blogflow/internal/model/dto/response"
	"blogflow/internal/repository"
)

type homeService struct {
	homeRepo repository.HomeRepository
}

func NewHomeService(homeRepo repository.HomeRepository) HomeService {
	return &homeService{homeRepo: homeRepo}
}

func (svc *homeService) GetHome(ctx context.Context) (*dtoresponse.HomeResponse, error) {
	return svc.homeRepo.GetHome(ctx)
}
