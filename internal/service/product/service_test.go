package product

import (
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"

	"github.com/stickpro/go-store/internal/dto"
	"github.com/stickpro/go-store/internal/models"
)

func TestBuildUpdateParams_KeepsExchangeOwnedFields(t *testing.T) {
	id := uuid.New()
	existing := &models.Product{
		ID:         id,
		ExternalID: pgtype.Text{String: "19c9f92b-81de-11f1-b9d9-00155ddf6800", Valid: true},
		Name:       "Name from ERP",
	}
	sku := "SKU-1"
	d := dto.UpdateProductDTO{
		ID:          id,
		Sku:         &sku,
		Quantity:    7,
		PriceRetail: decimal.RequireFromString("100.50"),
		IsEnable:    true,
	}

	got := buildUpdateParams(existing, d)

	if got.ExternalID != existing.ExternalID {
		t.Errorf("ExternalID = %+v, want %+v (admin update must not drop the ERP key)", got.ExternalID, existing.ExternalID)
	}
	if got.Name != existing.Name {
		t.Errorf("Name = %q, want %q", got.Name, existing.Name)
	}
	if got.ID != id {
		t.Errorf("ID = %v, want %v", got.ID, id)
	}
	if !got.Sku.Valid || got.Sku.String != sku {
		t.Errorf("Sku = %+v, want %q", got.Sku, sku)
	}
	if got.Quantity != 7 || !got.PriceRetail.Equal(d.PriceRetail) || !got.IsEnable {
		t.Errorf("admin-owned fields not taken from the DTO: %+v", got)
	}
}

func TestBuildUpdateParams_ManualProductStaysWithoutExternalID(t *testing.T) {
	existing := &models.Product{ID: uuid.New(), Name: "Manual"}

	got := buildUpdateParams(existing, dto.UpdateProductDTO{ID: existing.ID})

	if got.ExternalID.Valid {
		t.Errorf("ExternalID = %+v, want NULL for a product created on the site", got.ExternalID)
	}
}
