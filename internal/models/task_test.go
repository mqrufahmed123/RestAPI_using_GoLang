package models

import (
	"testing"
)

func TestCreateTaskRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		req     CreateTaskRequest
		wantErr bool
	}{
		{
			name: "Valid request",
			req: CreateTaskRequest{
				Title:       "Do homework",
				Description: "Math and science assignments",
			},
			wantErr: false,
		},
		{
			name: "Empty title",
			req: CreateTaskRequest{
				Title:       "",
				Description: "Some desc",
			},
			wantErr: true,
		},
		{
			name: "Too long title",
			req: CreateTaskRequest{
				Title:       "This title is way too long and should exceed one hundred characters limit easily as required by validation rules in code",
				Description: "Description",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateTaskRequest.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestUpdateTaskRequest_Validate(t *testing.T) {
	titleVal := "Valid Title"
	emptyTitle := ""
	longTitle := "This title is way too long and should exceed one hundred characters limit easily as required by validation rules in code"
	
	statusPending := StatusPending
	statusInvalid := TaskStatus("invalid_status")

	tests := []struct {
		name    string
		req     UpdateTaskRequest
		wantErr bool
	}{
		{
			name: "Valid update empty request (all nil)",
			req: UpdateTaskRequest{
				Title:       nil,
				Description: nil,
				Status:      nil,
			},
			wantErr: false,
		},
		{
			name: "Valid title and status update",
			req: UpdateTaskRequest{
				Title:  &titleVal,
				Status: &statusPending,
			},
			wantErr: false,
		},
		{
			name: "Empty title update (should error)",
			req: UpdateTaskRequest{
				Title: &emptyTitle,
			},
			wantErr: true,
		},
		{
			name: "Too long title update (should error)",
			req: UpdateTaskRequest{
				Title: &longTitle,
			},
			wantErr: true,
		},
		{
			name: "Invalid status update (should error)",
			req: UpdateTaskRequest{
				Status: &statusInvalid,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateTaskRequest.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
