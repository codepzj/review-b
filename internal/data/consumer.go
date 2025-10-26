package data

import (
	"context"

	v1 "review-c/api/review/v1"
	"review-c/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

type businessRepo struct {
	data *Data
	log  *log.Helper
}

// NewConsumerRepo .
func NewBusinessRepo(data *Data, logger log.Logger) biz.BusinessRepo {
	return &businessRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *businessRepo) SaveReply(ctx context.Context, g *biz.ReviewReply) (int64, error) {
	reply, err := r.data.client.ReplyReview(ctx, &v1.ReviewReplyRequest{
		ReviewId: g.ReviewID,
		StoreId:   g.StoreID,
		Content:   g.Content,
		PicInfo:   g.PicInfo,
		VideoInfo: g.VideoInfo,
	})
	if err != nil {
		return 0, err
	}
	return reply.ReplyId, nil
}
