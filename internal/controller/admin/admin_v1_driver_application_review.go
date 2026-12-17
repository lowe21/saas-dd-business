package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) DriverApplicationReview(ctx context.Context, req *v1.DriverApplicationReviewReq) (res *v1.DriverApplicationReviewRes, err error) {
	if _, err = service.Driver().ApplicationReviewByAdmin(ctx, &dto.DriverApplicationReviewByAdminIn{
		AdminID:       req.IdentityID,
		ApplicationID: req.ApplicationID,
		Status:        req.Status,
		RejectReason:  req.RejectReason,
	}); err != nil {
		return
	}

	return &v1.DriverApplicationReviewRes{}, nil
}
