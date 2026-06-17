package handler

import (
	"subscribe-service/internal/model"
	"subscribe-service/internal/service"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCreateSubscriptionRequest_toModel(t *testing.T) {
	tests := []struct {
		name      string
		input     createSubscriptionRequest
		want      model.Subscription
		wantErr   bool
		errFields []string
	}{
		{
			name: "valid input",
			input: createSubscriptionRequest{
				ServiceName: "Netflix",
				Price:       10,
				UserID:      "550e8400-e29b-41d4-a716-446655440000",
				StartDate:   "01-2023",
				EndDate:     nil,
			},
			want: model.Subscription{
				ServiceName: "Netflix",
				Price:       10,
				UserID:      uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				StartDate:   time.Date(2023, time.January, 1, 0, 0, 0, 0, time.UTC),
				EndDate:     nil,
			}},

		{
			name: "invalid user_id",
			input: createSubscriptionRequest{
				ServiceName: "Netflix",
				Price:       10,
				UserID:      "invalid-uuid",
				StartDate:   "01-2023",
				EndDate:     nil,
			},
			wantErr:   true,
			errFields: []string{"user_id"},
		},
		{
			name: "invalid start_date",
			input: createSubscriptionRequest{
				ServiceName: "Netflix",
				Price:       10,
				UserID:      "550e8400-e29b-41d4-a716-446655440000",
				StartDate:   "invalid-date",
				EndDate:     nil,
			},
			wantErr:   true,
			errFields: []string{"start_date"},
		},
		{
			name: "invalid end_date",
			input: createSubscriptionRequest{
				ServiceName: "Netflix",
				Price:       10,
				UserID:      "550e8400-e29b-41d4-a716-446655440000",
				StartDate:   "01-2023",
				EndDate:     new("invalid-date"),
			},
			wantErr:   true,
			errFields: []string{"end_date"},
		},
		{
			name: "multiple errors",
			input: createSubscriptionRequest{
				ServiceName: "Netflix",
				Price:       10,
				UserID:      "invalid-uuid",
				StartDate:   "invalid-date",
				EndDate:     new("invalid-date"),
			},
			wantErr:   true,
			errFields: []string{"user_id", "start_date", "end_date"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := createRequestToModel(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("unexpected no error")
				}
				ve, ok := err.(*service.ValidationError)
				if !ok {
					t.Fatalf("expected ValidationError but got %T", err)
				}
				for _, field := range tt.errFields {
					if !ve.HasField(field) {
						t.Fatalf("expected error for field %s but it was not present", field)
					}
				}
				return
			}

			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}

}
