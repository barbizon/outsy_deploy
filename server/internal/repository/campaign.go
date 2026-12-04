package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CampaignStep is one slide of a campaign popup.
type CampaignStep struct {
	Title string `json:"title"`
	Image string `json:"image"`
}

// Campaign is an Outsy Campaign (the outsy_campaign service) as the app shows it.
type Campaign struct {
	ID    uuid.UUID      `json:"id"`
	Name  string         `json:"name"`
	Steps []CampaignStep `json:"steps"`
}

type PostgresCampaignRepository struct {
	pool *pgxpool.Pool
}

func NewCampaignRepository(pool *pgxpool.Pool) *PostgresCampaignRepository {
	return &PostgresCampaignRepository{pool: pool}
}

// ListActive returns the campaigns that are on, inside their dates and meant for this country and
// city, newest first. A campaign without a country is for everyone; without a city, for its whole
// country. Campaigns without steps have nothing to show and are left out.
func (r *PostgresCampaignRepository) ListActive(ctx context.Context, country, city string) ([]Campaign, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, user_config FROM user_service_instances
		 WHERE service_key = 'outsy_campaign' AND active
		   AND from_date <= NOW() AND to_date >= NOW()
		   AND (country = '' OR (country = $1 AND (city = '' OR city = $2)))
		 ORDER BY created_at DESC`, country, city)
	if err != nil {
		return nil, fmt.Errorf("list campaigns: %w", err)
	}
	defer rows.Close()

	campaigns := []Campaign{}
	for rows.Next() {
		var c Campaign
		var raw []byte
		if err := rows.Scan(&c.ID, &raw); err != nil {
			return nil, fmt.Errorf("scan campaign: %w", err)
		}
		// The shape the console's service form saves.
		var cfg struct {
			Name  string `json:"campaign_name"`
			Steps []struct {
				Title string `json:"step_title"`
				Image string `json:"step_image"`
			} `json:"steps"`
		}
		if err := json.Unmarshal(raw, &cfg); err != nil || len(cfg.Steps) == 0 {
			continue
		}
		c.Name = cfg.Name
		for _, s := range cfg.Steps {
			c.Steps = append(c.Steps, CampaignStep{Title: s.Title, Image: s.Image})
		}
		campaigns = append(campaigns, c)
	}
	return campaigns, rows.Err()
}
