package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
)

type DifyFuncHandler struct {
	dpilotDB *dpilotdb.DPilotDB
	difyDB   *dpilotdb.DifyDB
}

func NewDifyFuncHandler(dpilotDB *dpilotdb.DPilotDB, difyDB *dpilotdb.DifyDB) *DifyFuncHandler {
	return &DifyFuncHandler{
		dpilotDB: dpilotDB,
		difyDB:   difyDB,
	}
}

// Handle - Handle function-related commands sent by user, it handles POST requests
// Parameter: receives a gin.Context object, through which request info, parameters and response can be accessed.
func (h *DifyFuncHandler) Handle(c *gin.Context) {
}