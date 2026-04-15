package pgmodels

import "time"

type DifyFuncEntity struct {
	Name        string    `json:"name"`
	AppId       string    `json:"app_id"`
	CreatedTime time.Time `json:"created_time"`
}
