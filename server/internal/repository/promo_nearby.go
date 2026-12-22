package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PromoSpot is what the promo page may show about a spot: what and roughly where, never who.
type PromoSpot struct {
	Title    string
	Category string
	Static   bool
	// EastKm and NorthKm are the spot's offset from the asked point.
	EastKm  float64
	NorthKm float64
}

type PromoNearbyRepository struct{ pool *pgxpool.Pool }

func NewPromoNearbyRepository(pool *pgxpool.Pool) *PromoNearbyRepository {
	return &PromoNearbyRepository{pool: pool}
}

// Nearest returns the closest public spots that are running now. Private spots, spots of circles and
// anything not shown on the map right now never appear.
func (r *PromoNearbyRepository) Nearest(ctx context.Context, lat, lng, radiusKm float64, limit int) ([]PromoSpot, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT COALESCE(NULLIF(s.title, ''), s.name, ''),
		       COALESCE(s.categories[1], ''),
		       s.activity_type = 'static',
		       (ST_X(s.location::geometry) - $1) * 111.32 * COS(RADIANS($2)),
		       (ST_Y(s.location::geometry) - $2) * 110.57
		FROM spots s
		WHERE s.location IS NOT NULL
		  AND s.is_private = false
		  AND s.active
		  AND s.archived_at IS NULL
		  AND NOT s.held
		  AND `+ownerNotLocked+`
		  AND ST_DWithin(s.location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, $3)
		  AND (s.activity_type != 'static' OR (s.event_start <= NOW() AND s.event_end > NOW()))
		ORDER BY ST_Distance(s.location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography)
		LIMIT $4`,
		lng, lat, radiusKm*1000, limit)
	if err != nil {
		return nil, fmt.Errorf("promo nearby spots: %w", err)
	}
	defer rows.Close()

	var spots []PromoSpot
	for rows.Next() {
		var s PromoSpot
		if err := rows.Scan(&s.Title, &s.Category, &s.Static, &s.EastKm, &s.NorthKm); err != nil {
			return nil, fmt.Errorf("scan promo spot: %w", err)
		}
		spots = append(spots, s)
	}
	return spots, rows.Err()
}
