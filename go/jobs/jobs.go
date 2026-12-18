// Package jobs holds queued work. Run a worker with `laravel queue:work`
// (systemd unit documented in docs/DEPLOY.md; not enabled on the test server
// yet). The gateway is the mock unless a real provider is approved.
package jobs

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
	"app/services"
	"app/sms"
)

var All = []any{
	SendSmsJob{},
}

// SendSmsJob delivers one queued message through the configured gateway
// (PHP SendSmsJob on the RabbitMQ `sms` queue; Go uses the DB queue driver).
type SendSmsJob struct {
	MessageID int64
}

// JobOptions routes sends to the `sms` queue with retries (PHP RabbitMQ
// sms_sc_queue worker; Go worker: `app queue:work --queue=sms`).
func (SendSmsJob) JobOptions() queue.Options {
	return queue.Options{Queue: "sms", Tries: 3, Backoff: []time.Duration{10 * time.Second, time.Minute, 5 * time.Minute}}
}

func (j SendSmsJob) Handle(ctx context.Context) error {
	message, err := model.Query[models.Message]().WhereEq("id", j.MessageID).First(ctx)
	if err != nil {
		return err
	}
	if message.Status != "queued" {
		return nil // already processed; idempotent
	}
	campaign, err := model.Query[models.Campaign]().WhereEq("id", message.CampaignID).First(ctx)
	if err != nil {
		return err
	}
	svc := services.From(ctx)
	sent, err := svc.Gateway.Send(ctx, sms.Outbound{
		To: message.Recipient, From: campaign.SenderLabel,
		Body: message.Body, Masking: campaign.Masking,
	})
	if err != nil {
		message.Status = "failed"
		msg := err.Error()
		message.Error = &msg
		if serr := model.Save(ctx, &message); serr != nil {
			return serr
		}
		return completeCampaignIfDone(ctx, campaign)
	}
	message.Status = sent.Status
	message.ProviderID = &sent.ProviderID
	if err := model.Save(ctx, &message); err != nil {
		return err
	}
	return completeCampaignIfDone(ctx, campaign)
}

// completeCampaignIfDone flips a queued campaign to completed once no
// message is still queued.
func completeCampaignIfDone(ctx context.Context, campaign models.Campaign) error {
	remaining, err := model.Query[models.Message]().
		WhereEq("campaign_id", campaign.ID).WhereEq("status", "queued").Count(ctx)
	if err != nil {
		return err
	}
	if remaining == 0 && campaign.Status == "queued" {
		campaign.Status = "completed"
		return model.Save(ctx, &campaign)
	}
	return nil
}
