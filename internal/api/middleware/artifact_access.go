package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/madhu72/artifactsmanager-core/models"
)

type PermissionChecker interface {
	CheckPermission(artifactID, userID, permission string) (bool, error)
}

type ArtifactReader interface {
	GetByID(string) (*models.Artifact, error)
}
type AmendmentReader interface {
	GetByID(string) (*models.Amendment, error)
}
type CommentReader interface {
	GetByID(string) (*models.Comment, error)
}

// ArtifactAccessMiddleware guards every artifact-specific route after JWT auth.
// Nested IDs are checked against their parent before any handler reads or writes.
func ArtifactAccessMiddleware(permissions PermissionChecker, artifacts ArtifactReader, amendments AmendmentReader, comments CommentReader) gin.HandlerFunc {
	return func(c *gin.Context) {
		artifactID := c.Param("id")
		if artifactID == "" {
			c.Next() // Collection endpoints already scope results to the current user.
			return
		}
		userID := GetUserID(c)
		if userID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}
		artifact, err := artifacts.GetByID(artifactID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "artifact not found"})
			return
		}
		suffix := strings.TrimPrefix(c.FullPath(), "/api/v1/artifacts/:id")
		required := "OWNER" // Unknown writes require the owner by default.
		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
			required = models.PermissionView
			if suffix == "/permissions" || suffix == "/share-links" {
				required = "OWNER"
			}
		} else {
			switch suffix {
			case "/amendments", "/amendments/:amendment_id":
				required = models.PermissionProposeChange
			case "/comments", "/comments/:comment_id", "/reactions":
				required = models.PermissionComment
			}
		}
		if artifact.CreatorID != userID {
			allowed := false
			if required != "OWNER" {
				allowed, err = permissions.CheckPermission(artifactID, userID, required)
				if err != nil {
					c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "could not verify artifact permission"})
					return
				}
			}
			if !allowed {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "artifact access denied"})
				return
			}
		}
		if amendmentID := c.Param("amendment_id"); amendmentID != "" {
			amendment, err := amendments.GetByID(amendmentID)
			if err != nil || amendment.ArtifactID != artifactID {
				c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "amendment not found"})
				return
			}
		}
		if commentID := c.Param("comment_id"); commentID != "" {
			comment, err := comments.GetByID(commentID)
			if err != nil || comment.ArtifactID != artifactID {
				c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "comment not found"})
				return
			}
		}
		c.Next()
	}
}
