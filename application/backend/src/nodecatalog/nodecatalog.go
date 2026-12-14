package nodecatalog

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type NodeCatalogItem struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	ServiceID   int64   `json:"service_id"`
	Service     string  `json:"service"`
}

type NodeCatalog struct {
	Actions    []NodeCatalogItem `json:"actions"`
	Conditions []NodeCatalogItem `json:"conditions"`
	Reactions  []NodeCatalogItem `json:"reactions"`
}

func list(db *gorm.DB, table string) ([]NodeCatalogItem, error) {
	items := make([]NodeCatalogItem, 0)
	err := db.Table(table + " AS t").
		Select("t.id, t.name, t.description, t.service_id, s.name AS service").
		Joins("JOIN services AS s ON s.id = t.service_id").
		Order("s.name, t.name").
		Scan(&items).Error
	return items, err
}

// GetNodeCatalog godoc
//
//	@Summary		Get the node catalog
//	@Description	Return the actions, conditions and reactions available in the database, grouped by kind and joined with their service.
//	@Tags			node-catalog
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	NodeCatalog
//	@Failure		500	{object}	map[string]string
//	@Router			/node-catalog [get]
func GetNodeCatalog(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		actions, err := list(db, "actions")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		conditions, err := list(db, "conditions")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		reactions, err := list(db, "reactions")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, NodeCatalog{
			Actions:    actions,
			Conditions: conditions,
			Reactions:  reactions,
		})
	}
}
