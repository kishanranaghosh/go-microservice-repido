package domain

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RiderFareModel struct {
	ID                primitive.ObjectID
	UserID            string `json:"user_id"`
	PackageSlug       string `json:"package_slug"`
	TotalPriceInCents int64  `json:"total_price_in_cents"`
}
