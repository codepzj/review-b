package service

import (
	"context"

	v1 "review-c/api/business/v1"
	"review-c/internal/biz"
)

type BusinessService struct {
	v1.UnimplementedBusinessServer
	uc *biz.BusinessUsecase
}

func NewBusinessService(uc *biz.BusinessUsecase) *BusinessService {
	return &BusinessService{uc: uc}
}

// CreateReply 商家端创建回复
func (s *BusinessService) CreateReply(ctx context.Context, req *v1.CreateReplyRequest) (*v1.CreateReplyResponse, error) {
	id, err := s.uc.CreateReply(ctx, &biz.ReviewReply{
		ReviewID:  req.ReviewId,
		StoreID:   req.StoreId,
		PicInfo:   req.PicInfo,
		VideoInfo: req.VideoInfo,
		Content:   req.Content,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateReplyResponse{ReplyId: id}, nil
}