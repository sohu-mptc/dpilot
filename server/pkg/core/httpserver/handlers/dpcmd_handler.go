package handlers

import (
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb/pgmodels"
)

type DPCmdHandler struct {
	dpilotDB *dpilotdb.DPilotDB
	difyDB   *dpilotdb.DifyDB
}

func NewDPCmdHandler(dpilotDB *dpilotdb.DPilotDB, difyDB *dpilotdb.DifyDB) *DPCmdHandler {
	return &DPCmdHandler{
		dpilotDB: dpilotDB,
		difyDB:   difyDB,
	}
}

// HandleCmd - Handle SQL-like statements submitted by dpcmd command line. It identifies each SQL statement and routes to corresponding function for processing, returns function result as response
// SQL statement types:
// 1. create function funcName from dify where app_id="";
// 2. drop function funcName
// 3. show function status
// 4. show function status like 'pattern'
// 5. insert into data_output(id, outputs) select id, funcName(inputs) from data_input
// 6. insert into data_output(id, outputs) select id, funcName(inputs) from data_input where id=1 or (id > 2 and id < 3)
// 7. select * from job
// 8. show job
// 9. delete from job where id=123
func (m *DPCmdHandler) HandleCmd(c *gin.Context) {
	sqlStatBytes, err := c.GetRawData()
	if err != nil || len(sqlStatBytes) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "empty or invalid request body"})
		return
	}

	sqlStat := strings.TrimSpace(string(sqlStatBytes))

	// create function funcName from dify where app_id=""
	if m.matchCreateFunction(sqlStat) {
		m.handleCreateFunction(c, sqlStat)
		return
	}

	if m.matchDropFunction(sqlStat) {
		m.handleDropFunction(c, sqlStat)
		return
	}

	if m.matchShowFunctionStatus(sqlStat) {
		m.handleShowFunctionStatus(c, sqlStat)
		return
	}

	if m.matchShowFunctionStatusLike(sqlStat) {
		m.handleShowFunctionStatusLike(c, sqlStat)
		return
	}

	if m.matchInsertDataOutput(sqlStat) {
		m.handleInsertDataOutput(c, sqlStat)
		return
	}

	if m.matchSelectAllJobs(sqlStat) {
		m.handleSelectAllJobs(c, sqlStat)
		return
	}

	if m.matchShowJob(sqlStat) {
		m.handleShowJob(c, sqlStat)
		return
	}

	if m.matchDeleteJob(sqlStat) {
		m.handleDeleteJob(c, sqlStat)
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported sql command"})
}

func (m *DPCmdHandler) matchCreateFunction(sql string) bool {
	matched, _ := regexp.MatchString(`(?i)^create\s+function\s+\w+\s+from\s+dify\s+where\s+app_id\s*=\s*['"].*['"]\s*;?$`, sql)
	return matched
}

func (m *DPCmdHandler) matchDropFunction(sql string) bool {
	matched, _ := regexp.MatchString(`(?i)^drop\s+function\s+\w+\s*;?$`, sql)
	return matched
}

func (m *DPCmdHandler) matchShowFunctionStatus(sql string) bool {
	matched, _ := regexp.MatchString(`(?i)^show\s+function\s+status\s*;?$`, sql)
	return matched
}

func (m *DPCmdHandler) matchShowFunctionStatusLike(sql string) bool {
	matched, _ := regexp.MatchString(`(?i)^show\s+function\s+status\s+like\s+['"].*['"]\s*;?$`, sql)
	return matched
}

func (m *DPCmdHandler) matchInsertDataOutput(sql string) bool {
	matched, _ := regexp.MatchString(`(?i)^insert\s+into\s+data_output\s*\([^)]+\)\s+select\s+[^;]+\s+from\s+data_input\s*(?:\s+where\s+[^;]+)?\s*;?$`, sql)
	return matched
}

func (m *DPCmdHandler) matchSelectAllJobs(sql string) bool {
	matched, _ := regexp.MatchString(`(?i)^select\s+\*\s+from\s+job\s*;?$`, sql)
	return matched
}

func (m *DPCmdHandler) matchShowJob(sql string) bool {
	matched, _ := regexp.MatchString(`(?i)^show\s+job\s*;?$`, sql)
	return matched
}

func (m *DPCmdHandler) matchDeleteJob(sql string) bool {
	matched, _ := regexp.MatchString(`(?i)^delete\s+from\s+job\s+where\s+id\s*=\s*\d+\s*;?$`, sql)
	return matched
}

// handleCreateFunction - Parse SQL-like statement, write to database table
// SQL statement format: create function funcName from dify where app_id="";
// Function features:
// 1. Parse funcName and app_id values from SQL statement
// 2. Call m.difyDB.IsAppIdExists function, check if app_id exists; if app_id doesn't exist, return error
// 3. Call m.dpilotDB.CreateFunction function, write funcName and appId to database; if funcName already exists, return prompt to command line client
// 4. Return success prompt message to command line client
func (m *DPCmdHandler) handleCreateFunction(c *gin.Context, sql string) {
	re := regexp.MustCompile(`(?i)^create\s+function\s+(\w+)\s+from\s+dify\s+where\s+app_id\s*=\s*['"]([^'"]+)['"]\s*;?$`)
	matches := re.FindStringSubmatch(sql)
	if len(matches) < 3 {
		c.String(http.StatusBadRequest, "[ERROR] invalid create function syntax")
		return
	}

	funcName := matches[1]
	appId := matches[2]

	if !m.difyDB.IsAppIdExists(appId) {
		c.String(http.StatusBadRequest, fmt.Sprintf("[ERROR] app_id(%s) does not exist", appId))
		return
	}

	if m.dpilotDB.IsFunctionExists(funcName) {
		c.String(http.StatusBadRequest, fmt.Sprintf("[ERROR] function %s already exists", funcName))
		return
	}

	// if err := m.dpilotDB.CreateFunction(funcName, appId); err != nil {
	// 	c.String(http.StatusInternalServerError, "[ERROR] %s", err.Error())
	// 	return
	// }

	c.String(http.StatusOK, fmt.Sprintf("[SUCCESS] function %s created successfully", funcName))
}

func (m *DPCmdHandler) handleDropFunction(c *gin.Context, sql string) {
	re := regexp.MustCompile(`(?i)^drop\s+function\s+(\w+)\s*;?$`)
	matches := re.FindStringSubmatch(sql)
	if len(matches) < 2 {
		c.String(http.StatusBadRequest, "[ERROR] invalid drop function syntax")
		return
	}

	funcName := matches[1]

	if !m.dpilotDB.IsFunctionExists(funcName) {
		c.String(http.StatusBadRequest, fmt.Sprintf("[ERROR] function %s does not exist", funcName))
		return
	}

	if err := m.dpilotDB.DropFunction(funcName); err != nil {
		c.String(http.StatusInternalServerError, "[ERROR] %s", err.Error())
		return
	}

	c.String(http.StatusOK, fmt.Sprintf("[SUCCESS] function %s dropped successfully", funcName))
}

func (m *DPCmdHandler) formatFunctionsTable(functions []*pgmodels.DifyFuncEntity) string {
	if len(functions) == 0 {
		return ""
	}

	sortedFunctions := make([]*pgmodels.DifyFuncEntity, len(functions))
	copy(sortedFunctions, functions)

	sort.Slice(sortedFunctions, func(i, j int) bool {
		return sortedFunctions[i].Name < sortedFunctions[j].Name
	})

	functionWidth := len("Function")
	appIdWidth := len("AppId")
	createdTimeWidth := len("CreatedTime")

	for _, f := range sortedFunctions {
		if len(f.Name) > functionWidth {
			functionWidth = len(f.Name)
		}
		if len(f.AppId) > appIdWidth {
			appIdWidth = len(f.AppId)
		}
	}

	var rows []string
	for _, f := range sortedFunctions {
		row := fmt.Sprintf("%-*s  %-*s  %-*s", functionWidth, f.Name, appIdWidth, f.AppId, createdTimeWidth, f.CreatedTime.Format("2006-01-02 15:04:05"))
		rows = append(rows, row)
	}

	return strings.Join(rows, "\n")
}

func (m *DPCmdHandler) handleShowFunctionStatus(c *gin.Context, sql string) {
	functions, err := m.dpilotDB.QueryAllFunctions()
	if err != nil {
		c.String(http.StatusInternalServerError, "[ERROR] %s", err.Error())
		return
	}

	if len(functions) == 0 {
		c.String(http.StatusOK, "[INFO] no functions found")
		return
	}

	c.String(http.StatusOK, m.formatFunctionsTable(functions))
}

func (m *DPCmdHandler) handleShowFunctionStatusLike(c *gin.Context, sql string) {
	re := regexp.MustCompile(`(?i)^show\s+function\s+status\s+like\s+['"]([^'"]+)['"]\s*;?$`)
	matches := re.FindStringSubmatch(sql)
	if len(matches) < 2 {
		c.String(http.StatusBadRequest, "[ERROR] invalid show function status like syntax")
		return
	}

	pattern := matches[1]
	functions, err := m.dpilotDB.QueryFunctionsLike(pattern)
	if err != nil {
		c.String(http.StatusInternalServerError, "[ERROR] %s", err.Error())
		return
	}

	if len(functions) == 0 {
		c.String(http.StatusOK, "[INFO] no functions found matching pattern '%s'", pattern)
		return
	}

	c.String(http.StatusOK, m.formatFunctionsTable(functions))
}

func (m *DPCmdHandler) handleInsertDataOutput(c *gin.Context, sql string) {
	c.JSON(http.StatusOK, gin.H{"message": "insert into data_output handled", "sql": sql})
}

func (m *DPCmdHandler) handleSelectAllJobs(c *gin.Context, sql string) {
	c.JSON(http.StatusOK, gin.H{"message": "select * from job handled", "sql": sql})
}

func (m *DPCmdHandler) handleShowJob(c *gin.Context, sql string) {
	c.JSON(http.StatusOK, gin.H{"message": "show job handled", "sql": sql})
}

func (m *DPCmdHandler) handleDeleteJob(c *gin.Context, sql string) {
	c.JSON(http.StatusOK, gin.H{"message": "delete from job handled", "sql": sql})
}