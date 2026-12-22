package identity

import (
	"context"
	"crypto/rand"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func NewDeviceID() string {
	return rand.Text() + rand.Text()
}

func DeviceTrusted(ctx context.Context, userID int64, deviceID string) (bool, error) {
	if deviceID == "" {
		return false, nil
	}
	updated, err := model.Query[models.TrustedDevice]().
		Where("user_id", "=", userID).Where("device_hash", "=", DeviceHash(deviceID)).
		Update(ctx, db.Values{"last_used_at": date.Now(ctx)})

	return updated > 0, err
}

func TrustDevice(ctx context.Context, userID int64, deviceID string) error {
	now := date.Now(ctx)
	_, err := db.Table("trusted_devices").Upsert(ctx,
		[]db.Values{{"user_id": userID, "device_hash": DeviceHash(deviceID), "last_used_at": now, "created_at": now}},
		[]string{"user_id", "device_hash"}, []string{"last_used_at"})

	return err
}
