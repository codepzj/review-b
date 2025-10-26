package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
)

// B端创建回复
type ReviewReply struct {
	ReviewID  int64
	StoreID   int64
	PicInfo   string
	VideoInfo string
	Content   string
}

type BusinessRepo interface {
	SaveReply(context.Context, *ReviewReply) (int64, error)
}

type BusinessUsecase struct {
	repo BusinessRepo
	log  *log.Helper
}

func NewBusinessUsecase(repo BusinessRepo, logger log.Logger) *BusinessUsecase {
	return &BusinessUsecase{repo: repo, log: log.NewHelper(logger)}
}

// 创建回复
func (uc *BusinessUsecase) CreateReply(ctx context.Context, c *ReviewReply) (int64, error) {
	uc.log.WithContext(ctx).Infof("CreateReply: %v", c)
	return uc.repo.SaveReply(ctx, c)
}
