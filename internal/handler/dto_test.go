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
				UserID:      "60601fee-2bf1-4721-ae6f-7636e79a0cba",
				StartDate:   "01-2023",
				EndDate:     nil,
			},
			want: model.Subscription{
				ServiceName: "Netflix",
				Price:       10,
				UserID:      uuid.MustParse("60601fee-2bf1-4721-ae6f-7636e79a0cba"),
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

func TestParseMonth(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    time.Time
		wantErr bool
	}{
		{
			name:  "valid month",
			input: "01-2023",
			want:  time.Date(2023, time.January, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:  "empty is not a format error",
			input: "",
			want:  time.Time{},
		},
		{
			name:    "invalid format",
			input:   "2023-01",
			wantErr: true,
		},
		{
			name:    "nonexistent month",
			input:   "13-2023",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ve := &service.ValidationError{}
			got := parseMonth("test_field", tt.input, ve)
			if tt.wantErr {
				if !ve.HasField("test_field") {
					t.Fatalf("expected error for field test_field but it was not present")
				}
				return
			}

			if ve.HasField("test_field") {
				t.Fatalf("unexpected format error: %v", ve)
			}

			if !got.Equal(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseUUID(t *testing.T) {
	const valid = "550e8400-e29b-41d4-a716-446655440000"
	tests := []struct {
		name    string
		input   string
		want    uuid.UUID
		wantErr bool
	}{
		{
			name:  "valid UUID",
			input: valid,
			want:  uuid.MustParse(valid),
		},
		{
			name:  "empty is not a format error",
			input: "",
			want:  uuid.Nil,
		},
		{
			name:    "invalid UUID",
			input:   "invalid-uuid",
			want:    uuid.Nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ve := &service.ValidationError{}
			got := parseUUID("user_id", tt.input, ve)
			if tt.wantErr {
				if !ve.HasField("user_id") {
					t.Fatalf("expected error for field user_id but it was not present")
				}
				return
			}

			if ve.HasField("user_id") {
				t.Fatalf("unexpected format error: %v", ve)
			}

			if got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseOptionalUUID(t *testing.T) {
	const valid = "550e8400-e29b-41d4-a716-446655440000"
	tests := []struct {
		name    string
		input   string
		want    *uuid.UUID
		wantErr bool
	}{
		{
			name:  "valid UUID",
			input: valid,
			want:  new(uuid.MustParse(valid)),
		},
		{
			name:  "empty means no filter",
			input: "",
			want:  nil,
		},
		{
			name:    "invalid UUID",
			input:   "invalid-uuid",
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ve := &service.ValidationError{}
			got := parseOptionalUUID("user_id", tt.input, ve)
			if tt.wantErr {
				if !ve.HasField("user_id") {
					t.Fatalf("expected error for field user_id but it was not present")
				}
				return
			}

			if ve.HasField("user_id") {
				t.Fatalf("unexpected format error: %v", ve)
			}

			if (got == nil) != (tt.want == nil) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			if got != nil && *got != *tt.want {
				t.Fatalf("got %v, want %v", *got, *tt.want)
			}
		})
	}
}

func TestParseIntOrDefault(t *testing.T) {
	tests := []struct {
		name    string
		field   string
		input   string
		def     int
		want    int
		wantErr bool
	}{
		{
			name:  "valid integer",
			field: "test_field",
			input: "42",
			def:   10,
			want:  42,
		},
		{
			name:  "empty input returns default",
			field: "test_field",
			input: "",
			def:   10,
			want:  10,
		},
		{
			name:    "invalid integer",
			field:   "test_field",
			input:   "invalid",
			def:     10,
			want:    10,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ve := &service.ValidationError{}
			got := parseIntOrDefault(tt.field, tt.input, tt.def, ve)
			if tt.wantErr {
				if !ve.HasField(tt.field) {
					t.Fatalf("expected error for field %s but it was not present", tt.field)
				}
				return
			}

			if got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestListFilterFromQuery(t *testing.T) {
	tests := []struct {
		name      string
		input     listSubscriptionQuery
		want      service.ListSubscriptionFilter
		wantError bool
	}{
		{
			name: "valid input with all fields",
			input: listSubscriptionQuery{
				ServiceName: "Netflix",
				UserID:      "550e8400-e29b-41d4-a716-446655440000",
				Page:        "2",
				PageSize:    "20",
			},
			want: service.ListSubscriptionFilter{
				ServiceName: new("Netflix"),
				UserID:      new(uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")),
				Limit:       20,
				Offset:      20,
			},
		},
		{
			name:  "valid input with only required fields",
			input: listSubscriptionQuery{},
			want: service.ListSubscriptionFilter{
				ServiceName: nil,
				UserID:      nil,
				Limit:       defaultPageSize,
				Offset:      0,
			},
		},
		{
			name: "invalid page and page_size",
			input: listSubscriptionQuery{
				Page:     "invalid",
				PageSize: "invalid",
			},
			want: service.ListSubscriptionFilter{
				ServiceName: nil,
				UserID:      nil,
				Limit:       defaultPageSize,
				Offset:      0,
			},
			wantError: true,
		},
		{
			name:  "page_size above max is clamped to maxPageSize",
			input: listSubscriptionQuery{Page: "1", PageSize: "500"},
			want: service.ListSubscriptionFilter{
				Limit:  maxPageSize,
				Offset: 0,
			},
		},
		{
			name:  "page_size below 1 falls back to default",
			input: listSubscriptionQuery{Page: "2", PageSize: "0"},
			want: service.ListSubscriptionFilter{
				Limit:  defaultPageSize,
				Offset: defaultPageSize,
			},
		},
		{
			name:  "page below 1 is clamped to first page",
			input: listSubscriptionQuery{Page: "0", PageSize: "10"},
			want: service.ListSubscriptionFilter{
				Limit:  10,
				Offset: 0,
			},
		},
		{
			name:  "offset is computed from clamped page and size",
			input: listSubscriptionQuery{Page: "3", PageSize: "150"},
			want: service.ListSubscriptionFilter{
				Limit:  maxPageSize,
				Offset: 200,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := listFilterFromQuery(tt.input)
			if tt.wantError {
				if err == nil {
					t.Fatalf("expected error but got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got.UserID != nil && tt.want.UserID != nil {
				if *got.UserID != *tt.want.UserID {
					t.Fatalf("got UserID %v, want %v", got.UserID, tt.want.UserID)
				}
			} else if got.UserID != tt.want.UserID { // оба должны быть nil
				t.Fatalf("got UserID %v, want %v", got.UserID, tt.want.UserID)
			}

			if got.ServiceName != nil && tt.want.ServiceName != nil {
				if *got.ServiceName != *tt.want.ServiceName {
					t.Fatalf("got ServiceName %v, want %v", got.ServiceName, tt.want.ServiceName)
				}
			} else if got.ServiceName != tt.want.ServiceName { // оба должны быть nil
				t.Fatalf("got ServiceName %v, want %v", got.ServiceName, tt.want.ServiceName)
			}

			if got.Limit != tt.want.Limit {
				t.Fatalf("got Limit %d, want %d", got.Limit, tt.want.Limit)
			}

			if got.Offset != tt.want.Offset {
				t.Fatalf("got Offset %d, want %d", got.Offset, tt.want.Offset)
			}
		})
	}

}
