package api_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/madhu72/artifactsmanager-ce/internal/api"
	"github.com/madhu72/artifactsmanager-ce/internal/api/handlers"
	"github.com/madhu72/artifactsmanager-ce/internal/api/middleware"
	"github.com/madhu72/artifactsmanager-ce/internal/crypto"
	"github.com/madhu72/artifactsmanager-ce/internal/db"
	"github.com/madhu72/artifactsmanager-ce/internal/db/repositories"
	"github.com/madhu72/artifactsmanager-ce/internal/services"
	"github.com/madhu72/artifactsmanager-ce/internal/storage"
	"github.com/madhu72/artifactsmanager-ce/pkg/utils"
	"github.com/madhu72/artifactsmanager-core/models"
)

type accessFixture struct {
	router      *gin.Engine
	tokens      map[string]string
	permissions *services.PermissionService
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func newAccessFixture(t *testing.T) *accessFixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	root := t.TempDir()
	database, err := db.NewBadgerDB(filepath.Join(root, "db"))
	must(t, err)
	t.Cleanup(func() { must(t, database.Close()) })
	users := repositories.NewUserRepository(database)
	artifacts := repositories.NewArtifactRepository(database)
	chains := repositories.NewBlockchainRepository(database)
	permissions := repositories.NewPermissionRepository(database)
	amendments := repositories.NewAmendmentRepository(database)
	groups := repositories.NewGroupRepository(database)
	comments := repositories.NewCommentRepository(database)
	reactions := repositories.NewReactionRepository(database)
	links := repositories.NewShareableLinkRepository(database)
	files, err := storage.NewFileStorage(filepath.Join(root, "files"), 1)
	must(t, err)
	search, err := services.NewSearchService(filepath.Join(root, "search"))
	must(t, err)
	t.Cleanup(func() { must(t, search.Close()) })
	chainService := services.NewBlockchainService(chains, 2)
	permissionService := services.NewPermissionService(permissions, artifacts, chainService, groups)
	amendmentService := services.NewAmendmentService(amendments, artifacts, files, chainService, permissionService)
	config := &utils.Config{JWT: utils.JWTConfig{Secret: "test-secret"}}
	f := &accessFixture{router: gin.New(), tokens: map[string]string{}, permissions: permissionService}
	for _, id := range []string{"owner", "peer"} {
		must(t, users.Create(&models.User{ID: id, Username: id, Email: id + "@example.test"}))
		f.tokens[id], err = crypto.GenerateToken(id, id, config.JWT.Secret, time.Hour)
		must(t, err)
	}
	for id, creator := range map[string]string{"private": "owner", "peer-artifact": "peer"} {
		contents := []byte("private content for " + id)
		directory := filepath.Join(root, "files", id)
		must(t, os.MkdirAll(directory, 0700))
		path := filepath.Join(directory, "original")
		must(t, os.WriteFile(path, contents, 0600))
		artifact := &models.Artifact{ID: id, CreatorID: creator, Name: "Confidential " + id, CurrentVersion: 1, CurrentHash: crypto.HashBytes(contents), FilePath: path, FileSize: int64(len(contents)), MimeType: "text/plain", CreatedAt: time.Now()}
		must(t, artifacts.Create(artifact))
		_, err := chainService.CreateBlockchain(id, creator, artifact.CurrentHash, map[string]interface{}{"file_size": artifact.FileSize})
		must(t, err)
		must(t, search.IndexArtifact(artifact))
		must(t, comments.Create(&models.Comment{ID: id + "-comment", ArtifactID: id, UserID: creator, Content: "private comment"}))
		must(t, amendments.Create(&models.Amendment{ID: id + "-amendment", ArtifactID: id, ProposerID: creator, FilePath: path, FileHash: artifact.CurrentHash, Status: "PENDING"}))
	}
	api.SetupRoutes(f.router, config,
		handlers.NewAuthHandler(services.NewAuthService(users, config.JWT.Secret, time.Hour, time.Hour)),
		handlers.NewArtifactHandler(services.NewArtifactService(artifacts, chainService, files, search), chainService, search),
		handlers.NewPermissionHandler(permissionService, users), handlers.NewAmendmentHandler(amendmentService),
		handlers.NewGroupHandler(services.NewGroupService(groups, users), users),
		handlers.NewCommentHandler(services.NewCommentService(comments, users)),
		handlers.NewReactionHandler(services.NewReactionService(reactions)),
		handlers.NewShareableLinkHandler(services.NewShareableLinkService(links, artifacts, amendments, permissionService)),
		middleware.ArtifactAccessMiddleware(permissionService, artifacts, amendments, comments))
	return f
}

func (f *accessFixture) request(t *testing.T, user, method, path, body string, expected int) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if user != "" {
		request.Header.Set("Authorization", "Bearer "+f.tokens[user])
	}
	response := httptest.NewRecorder()
	f.router.ServeHTTP(response, request)
	if response.Code != expected {
		t.Fatalf("%s %s as %s: got %d, want %d: %s", method, path, user, response.Code, expected, response.Body)
	}
	return response
}

func (f *accessFixture) grant(t *testing.T, level string, expiresAt int64) {
	t.Helper()
	_, err := f.permissions.GrantPermission("private", "peer", "owner", level, expiresAt)
	must(t, err)
}

func TestUnsharedArtifactDeniedAcrossAllRoutes(t *testing.T) {
	f := newAccessFixture(t)
	for _, route := range f.router.Routes() {
		if !strings.HasPrefix(route.Path, "/api/v1/artifacts/:id") {
			continue
		}
		path := strings.NewReplacer(":id", "private", ":amendment_id", "private-amendment", ":comment_id", "private-comment", ":version", "1", ":user_id", "peer").Replace(route.Path)
		t.Run(route.Method+" "+route.Path, func(t *testing.T) { f.request(t, "peer", route.Method, path, "{}", 403) })
	}
	f.request(t, "", "GET", "/api/v1/artifacts/private/download", "", 401)
	f.request(t, "owner", "GET", "/api/v1/artifacts/missing/download", "", 404)
}

func TestPermissionLevelsExpiryRevocationAndOwnerAccess(t *testing.T) {
	f := newAccessFixture(t)
	readPaths := []string{"", "/download", "/history", "/version/1", "/verify", "/chain", "/chain/validate", "/chain/diagnostics", "/comments", "/comments/private-comment", "/comments/private-comment/replies", "/amendments", "/amendments/private-amendment", "/amendments/private-amendment/download", "/reactions", "/check-permission"}
	for _, suffix := range readPaths {
		f.request(t, "owner", "GET", "/api/v1/artifacts/private"+suffix, "", 200)
	}
	validation := f.request(t, "owner", "GET", "/api/v1/artifacts/private/chain/validate", "", 200)
	var result struct {
		Valid bool `json:"valid"`
	}
	must(t, json.Unmarshal(validation.Body.Bytes(), &result))
	if !result.Valid {
		t.Fatal("persisted chain was invalid")
	}
	f.grant(t, "VIEW", 0)
	for _, suffix := range readPaths {
		f.request(t, "peer", "GET", "/api/v1/artifacts/private"+suffix, "", 200)
	}
	for _, suffix := range []string{"/permissions", "/share-links"} {
		f.request(t, "peer", "GET", "/api/v1/artifacts/private"+suffix, "", 403)
	}
	for _, suffix := range []string{"/comments", "/reactions", "/amendments", "/share-links", "/share"} {
		f.request(t, "peer", "POST", "/api/v1/artifacts/private"+suffix, "{}", 403)
	}
	f.request(t, "peer", "PUT", "/api/v1/artifacts/private/metadata", `{"name":"unauthorized"}`, 403)
	f.grant(t, "COMMENT", 0)
	f.request(t, "peer", "POST", "/api/v1/artifacts/private/comments", `{"content":"allowed comment"}`, 201)
	f.request(t, "peer", "POST", "/api/v1/artifacts/private/amendments", "{}", 403)
	f.grant(t, "PROPOSE_CHANGE", 0)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	must(t, writer.WriteField("title", "proposal"))
	part, err := writer.CreateFormFile("file", "proposal.txt")
	must(t, err)
	_, err = part.Write([]byte("proposed content"))
	must(t, err)
	must(t, writer.Close())
	request := httptest.NewRequest("POST", "/api/v1/artifacts/private/amendments", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Authorization", "Bearer "+f.tokens["peer"])
	response := httptest.NewRecorder()
	f.router.ServeHTTP(response, request)
	if response.Code != 201 {
		t.Fatalf("proposal denied: %d %s", response.Code, response.Body)
	}
	f.request(t, "peer", "POST", "/api/v1/artifacts/private/amendments/private-amendment/approve", "{}", 403)
	must(t, f.permissions.RevokePermission("private", "peer", "owner"))
	for _, suffix := range readPaths {
		f.request(t, "peer", "GET", "/api/v1/artifacts/private"+suffix, "", 403)
	}
	f.grant(t, "VIEW", time.Now().Add(-time.Hour).Unix())
	f.request(t, "peer", "GET", "/api/v1/artifacts/private/download", "", 403)
	f.request(t, "owner", "GET", "/api/v1/artifacts/private/download", "", 200)
}

func TestNestedRecordsCannotBypassArtifactAccess(t *testing.T) {
	f := newAccessFixture(t)
	for _, suffix := range []string{"/comments/private-comment", "/comments/private-comment/replies", "/amendments/private-amendment", "/amendments/private-amendment/download"} {
		f.request(t, "peer", "GET", "/api/v1/artifacts/peer-artifact"+suffix, "", 404)
	}
	for _, suffix := range []string{"/amendments/private-amendment/approve", "/amendments/private-amendment/reject"} {
		f.request(t, "peer", "POST", "/api/v1/artifacts/peer-artifact"+suffix, "{}", 404)
	}
	f.request(t, "peer", "PUT", "/api/v1/artifacts/peer-artifact/comments/private-comment", `{"content":"spoof"}`, 404)
	f.request(t, "peer", "DELETE", "/api/v1/artifacts/peer-artifact/comments/private-comment", "", 404)
	f.request(t, "peer", "DELETE", "/api/v1/artifacts/peer-artifact/amendments/private-amendment", "", 404)
}

func TestSearchAndSuggestionsDoNotExposePrivateArtifacts(t *testing.T) {
	f := newAccessFixture(t)
	for _, path := range []string{"/api/v1/artifacts", "/api/v1/artifacts/search?q=Confidential", "/api/v1/artifacts/autocomplete?q=conf"} {
		response := f.request(t, "peer", "GET", path, "", 200)
		if strings.Contains(response.Body.String(), "Confidential private") {
			t.Fatalf("private name leaked: %s", response.Body)
		}
	}
	response := f.request(t, "owner", "GET", "/api/v1/artifacts/autocomplete?q=conf", "", 200)
	if !strings.Contains(response.Body.String(), "Confidential private") {
		t.Fatalf("owner suggestion missing: %s", response.Body)
	}
	response = f.request(t, "peer", "GET", "/api/v1/artifacts/search-stats", "", 200)
	var stats struct {
		Stats struct {
			Count int `json:"document_count"`
		} `json:"stats"`
	}
	must(t, json.Unmarshal(response.Body.Bytes(), &stats))
	if stats.Stats.Count != 1 {
		t.Fatalf("count includes other users' artifacts: %s", response.Body)
	}
}
