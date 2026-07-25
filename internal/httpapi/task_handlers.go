package httpapi

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/gograbtask/gograbtask/internal/domain"
	"github.com/gograbtask/gograbtask/internal/service"
)

func (a *API) dashboardStats(c *gin.Context) {
	stats, err := a.store.DashboardStats(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, stats)
}

func (a *API) listWeeks(c *gin.Context) {
	weeks, err := a.store.ListWeeks(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": weeks})
}

func parseTaskFilter(c *gin.Context) domain.TaskFilter {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	filter := domain.TaskFilter{
		WeekKey: c.Query("week_key"), Department: c.Query("department"),
		Search: c.Query("search"), Page: page, PageSize: pageSize,
	}
	if status := domain.TaskStatus(c.Query("status")); domain.ValidStatuses[status] {
		filter.Status = status
	}
	switch c.Query("scope") {
	case "mine":
		filter.AssigneeID = currentUser(c).ID
	case "created":
		filter.CreatedByID = currentUser(c).ID
	case "review":
		filter.Status = domain.StatusWaitingReview
	}
	return filter
}

func (a *API) listTasks(c *gin.Context) {
	page, err := a.store.ListTasks(c.Request.Context(), parseTaskFilter(c))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (a *API) getTask(c *gin.Context) {
	if !validID(c.Param("id")) {
		writeError(c, domain.ErrNotFound)
		return
	}
	task, err := a.store.GetTask(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"task": task})
}

func (a *API) createTask(c *gin.Context) {
	var input service.CreateTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		validationError(c, "Complete the title, points, week, and schedule fields.")
		return
	}
	task, err := a.service.CreateTask(c.Request.Context(), currentUser(c), input)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"task": task})
}

func (a *API) updateTask(c *gin.Context) {
	if !validID(c.Param("id")) {
		writeError(c, domain.ErrNotFound)
		return
	}
	var input service.UpdateTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		validationError(c, "The task update is invalid.")
		return
	}
	task, err := a.service.UpdateTask(c.Request.Context(), currentUser(c), c.Param("id"), input)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"task": task})
}

func (a *API) deleteTask(c *gin.Context) {
	if !validID(c.Param("id")) {
		writeError(c, domain.ErrNotFound)
		return
	}
	if err := a.service.DeleteTask(c.Request.Context(), currentUser(c), c.Param("id")); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (a *API) taskEvents(c *gin.Context) {
	if !validID(c.Param("id")) {
		writeError(c, domain.ErrNotFound)
		return
	}
	events, err := a.store.ListTaskEvents(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": events})
}

func (a *API) reviewTask(c *gin.Context) {
	var input struct {
		Action  string `json:"action"`
		Comment string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || (input.Action != "approve" && input.Action != "reject") {
		validationError(c, "Action must be approve or reject.")
		return
	}
	task, err := a.service.ReviewTask(
		c.Request.Context(), currentUser(c), c.Param("id"), input.Action == "approve", input.Comment,
	)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"task": task})
}

func (a *API) setTaskWindow(c *gin.Context) {
	var input struct {
		Open bool `json:"open"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		validationError(c, "The window state is required.")
		return
	}
	task, err := a.service.SetTaskOpen(c.Request.Context(), currentUser(c), c.Param("id"), input.Open)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"task": task})
}

func (a *API) batchTaskWindow(c *gin.Context) {
	var input struct {
		WeekKey string `json:"week_key"`
		Open    bool   `json:"open"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		validationError(c, "Week and window state are required.")
		return
	}
	count, err := a.service.BatchWindow(c.Request.Context(), currentUser(c), input.WeekKey, input.Open)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": count})
}

func (a *API) claimTask(c *gin.Context) {
	task, err := a.service.ClaimTask(c.Request.Context(), currentUser(c), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"task": task})
}

func (a *API) returnTask(c *gin.Context) {
	task, err := a.service.ReturnTask(c.Request.Context(), currentUser(c), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"task": task})
}

func (a *API) transferTask(c *gin.Context) {
	var input struct {
		AssigneeID string `json:"assignee_id"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || !validID(input.AssigneeID) {
		validationError(c, "A valid assignee is required.")
		return
	}
	task, err := a.service.TransferTask(
		c.Request.Context(), currentUser(c), c.Param("id"), input.AssigneeID,
	)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"task": task})
}

func (a *API) submitTask(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, a.config.MaxUploadBytes+1024*1024)
	if err := c.Request.ParseMultipartForm(a.config.MaxUploadBytes); err != nil {
		validationError(c, "The submission is too large or malformed.")
		return
	}
	feedback := strings.TrimSpace(c.PostForm("feedback"))
	materialPath, materialName := "", ""
	file, header, err := c.Request.FormFile("material")
	if err != nil && !errors.Is(err, http.ErrMissingFile) {
		validationError(c, "The uploaded file could not be read.")
		return
	}
	if file != nil {
		defer file.Close()
		extension := strings.ToLower(filepath.Ext(header.Filename))
		allowed := map[string]bool{
			".pdf": true, ".docx": true, ".xlsx": true, ".png": true,
			".jpg": true, ".jpeg": true, ".zip": true,
		}
		if !allowed[extension] {
			validationError(c, "Allowed file types: PDF, DOCX, XLSX, PNG, JPG, and ZIP.")
			return
		}
		if err := os.MkdirAll(a.config.UploadDir, 0o750); err != nil {
			writeError(c, err)
			return
		}
		materialPath = uuid.NewString() + extension
		materialName = filepath.Base(header.Filename)
		targetPath := filepath.Join(a.config.UploadDir, materialPath)
		target, err := os.OpenFile(targetPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
		if err != nil {
			writeError(c, err)
			return
		}
		_, copyErr := io.Copy(target, io.LimitReader(file, a.config.MaxUploadBytes+1))
		closeErr := target.Close()
		if copyErr != nil || closeErr != nil {
			_ = os.Remove(targetPath)
			writeError(c, fmt.Errorf("save material: %w", copyErr))
			return
		}
	}
	task, err := a.service.SubmitTask(
		c.Request.Context(), currentUser(c), c.Param("id"), feedback, materialPath, materialName,
	)
	if err != nil {
		if materialPath != "" {
			_ = os.Remove(filepath.Join(a.config.UploadDir, materialPath))
		}
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"task": task})
}

func (a *API) reviewSubmission(c *gin.Context) {
	var input struct {
		Action  string `json:"action"`
		Comment string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		validationError(c, "Review action is required.")
		return
	}
	task, err := a.service.ReviewSubmission(
		c.Request.Context(), currentUser(c), c.Param("id"), input.Action, input.Comment,
	)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"task": task})
}

func (a *API) downloadMaterial(c *gin.Context) {
	task, err := a.store.GetTask(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	if !task.HasMaterial || filepath.Base(task.MaterialPath) != task.MaterialPath {
		writeError(c, domain.ErrNotFound)
		return
	}
	fullPath := filepath.Join(a.config.UploadDir, task.MaterialPath)
	if _, err := os.Stat(fullPath); err != nil {
		writeError(c, domain.ErrNotFound)
		return
	}
	c.FileAttachment(fullPath, task.MaterialName)
}

func (a *API) exportTasks(c *gin.Context) {
	filter := parseTaskFilter(c)
	filter.Page, filter.PageSize = 1, 100
	var tasks []domain.Task
	for {
		page, err := a.store.ListTasks(c.Request.Context(), filter)
		if err != nil {
			writeError(c, err)
			return
		}
		tasks = append(tasks, page.Items...)
		if filter.Page >= page.TotalPages {
			break
		}
		filter.Page++
	}
	filename := fmt.Sprintf("gograbtask-%s.csv", time.Now().Format("20060102-150405"))
	c.Header("Content-Disposition", `attachment; filename="`+filename+`"`)
	c.Header("Content-Type", "text/csv; charset=utf-8")
	_, _ = c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})
	writer := csv.NewWriter(c.Writer)
	_ = writer.Write([]string{
		"Code", "Title", "Description", "Points", "Department", "Status",
		"Assignee", "Feedback", "Week", "Created at", "Updated at",
	})
	for _, task := range tasks {
		_ = writer.Write([]string{
			task.Code, task.Title, task.Description, strconv.Itoa(task.Points),
			task.Department, string(task.Status), task.AssigneeName, task.Feedback,
			task.WeekKey, task.CreatedAt.Format(time.RFC3339), task.UpdatedAt.Format(time.RFC3339),
		})
	}
	writer.Flush()
}

func (a *API) listPublicTasks(c *gin.Context) {
	if err := a.service.AuthorizePublic(c.Request.Context(), c.GetHeader("X-Public-Password")); err != nil {
		writeError(c, err)
		return
	}
	filter := parseTaskFilter(c)
	filter.PageSize = min(filter.PageSize, 50)
	page, err := a.store.ListTasks(c.Request.Context(), filter)
	if err != nil {
		writeError(c, err)
		return
	}
	items := make([]domain.PublicTask, 0, len(page.Items))
	for _, task := range page.Items {
		items = append(items, domain.PublicTask{
			ID: task.ID, Code: task.Code, Title: task.Title, Description: task.Description,
			Points: task.Points, Department: task.Department, Status: task.Status,
			AssigneeName: task.AssigneeName, ScheduledAt: task.ScheduledAt,
			ClaimDeadline: task.ClaimDeadline, WeekKey: task.WeekKey,
			CreatedAt: task.CreatedAt, PreferenceCount: task.PreferenceCount,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"items": items, "total": page.Total, "page": page.Page,
		"page_size": page.PageSize, "total_pages": page.TotalPages,
	})
}

func validID(value string) bool {
	_, err := uuid.Parse(value)
	return err == nil
}
