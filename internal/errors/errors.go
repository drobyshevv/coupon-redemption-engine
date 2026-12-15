package errs

import "errors"

var (
	ErrCampaignMaxRedemptionsReached  = errors.New("campaign max redemptions reached")
	ErrCampaignUserLimitReached       = errors.New("campaign user limit reached")
	ErrCampaignNotFound               = errors.New("campaign not found")
	ErrRedemptionAlreadyExists        = errors.New("redemption already exists")
	ErrRedemptionAlreadyCancelled     = errors.New("redemption already cancelled")
	ErrRedemptionNotFound             = errors.New("redemption not found")
	ErrCampaignRedemptionCountInvalid = errors.New("redemption count invalid")
)
