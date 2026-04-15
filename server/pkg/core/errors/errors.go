package errors

import sterrors "errors"

var (
	ErrUserNotFound           = sterrors.New("user not found")
	ErrTeamNotFound           = sterrors.New("team not found")
	ErrJobNotFound            = sterrors.New("job not found")
	ErrInvalidCredentials     = sterrors.New("invalid credentials")
	ErrWrongOldPassword       = sterrors.New("wrong old password")
	ErrUsernameExists         = sterrors.New("username already exists")
	ErrTeamNameExists         = sterrors.New("team name already exists")
	ErrDifyConfigNotFound     = sterrors.New("dify config not found")
	ErrN8NConfigNotFound      = sterrors.New("n8n config not found")
	ErrJobRunningCannotEdit   = sterrors.New("job is running and cannot be edited")
	ErrJobRunningCannotDelete = sterrors.New("job is running and cannot be deleted")
)
