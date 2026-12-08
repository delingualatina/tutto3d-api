package models

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

type MaterialFinish struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Hex         string `json:"hex"`
	Description string `json:"description"`
}

type Dimensions struct {
	Height   string `json:"height"`
	Diameter string `json:"diameter,omitempty"`
	Width    string `json:"width,omitempty"`
	Depth    string `json:"depth,omitempty"`
	Weight   string `json:"weight"`
}

type Specs struct {
	LayerResolution string `json:"layerResolution"`
	Material        string `json:"material"`
	BulbSocket      string `json:"bulbSocket,omitempty"`
	Tuning          string `json:"tuning,omitempty"`
	Pickups         string `json:"pickups,omitempty"`
	Irrigation      string `json:"irrigation,omitempty"`
	CableType       string `json:"cableType,omitempty"`
	ProductionTime  string `json:"productionTime"`
}

type Product struct {
	ID               string           `json:"id"`
	Slug             string           `json:"slug"`
	Name             string           `json:"name"`
	Tagline          string           `json:"tagline"`
	Description      string           `json:"description"`
	Category         string           `json:"category"`
	CategoryShort    string           `json:"categoryShort,omitempty"`
	Price            float64          `json:"price"`
	Currency         string           `json:"currency"`
	InstallmentsText string           `json:"installmentsText"`
	Image            string           `json:"image"`
	GalleryImages    []string         `json:"galleryImages"`
	Dimensions       Dimensions       `json:"dimensions"`
	Specs            Specs            `json:"specs"`
	Finishes         []MaterialFinish `json:"finishes"`
	StockStatus      string           `json:"stockStatus"`
	StockText        string           `json:"stockText"`
	Featured         bool             `json:"featured"`
	IsHero           bool             `json:"isHero"`
	IsPaused         bool             `json:"isPaused"`
	Rating           float64          `json:"rating"`
	ReviewsCount     int              `json:"reviewsCount"`
	CreatedAt        *time.Time       `json:"createdAt,omitempty"`
	UpdatedAt        *time.Time       `json:"updatedAt,omitempty"`
}

var slugRe = regexp.MustCompile(`[^a-z0-9-]+`)
var multiDashRe = regexp.MustCompile(`-{2,}`)

func Slugify(input string) string {
	s := strings.ToLower(strings.TrimSpace(input))
	replacer := strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
		" ", "-", "_", "-",
	)
	s = replacer.Replace(s)
	s = slugRe.ReplaceAllString(s, "-")
	s = multiDashRe.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func (p *Product) NormalizeAndValidate() error {
	p.Name = strings.TrimSpace(p.Name)
	p.Slug = strings.TrimSpace(p.Slug)
	p.ID = strings.TrimSpace(p.ID)
	p.Category = strings.TrimSpace(p.Category)
	p.CategoryShort = strings.TrimSpace(p.CategoryShort)
	p.Currency = strings.TrimSpace(p.Currency)
	p.StockStatus = strings.TrimSpace(p.StockStatus)

	if p.Name == "" {
		return errors.New("name is required")
	}
	if p.Category == "" {
		return errors.New("category is required")
	}
	if p.Price < 0 {
		return errors.New("price must be non-negative")
	}

	if p.Slug == "" {
		p.Slug = Slugify(p.Name)
	} else {
		p.Slug = Slugify(p.Slug)
	}
	if p.Slug == "" {
		return errors.New("slug could not be generated from name")
	}
	if p.ID == "" {
		p.ID = p.Slug
	}
	if p.Currency == "" {
		p.Currency = "ARS"
	}
	if p.StockStatus == "" {
		p.StockStatus = "in_stock"
	}
	if p.StockStatus != "in_stock" && p.StockStatus != "made_to_order" {
		return errors.New("stockStatus must be 'in_stock' or 'made_to_order'")
	}
	if p.GalleryImages == nil {
		if p.Image != "" {
			p.GalleryImages = []string{p.Image}
		} else {
			p.GalleryImages = []string{}
		}
	}
	if p.Finishes == nil {
		p.Finishes = []MaterialFinish{}
	}
	if p.Rating == 0 {
		p.Rating = 5.0
	}
	if p.Rating < 0 || p.Rating > 5 {
		return errors.New("rating must be between 0 and 5")
	}
	if p.ReviewsCount < 0 {
		return errors.New("reviewsCount must be non-negative")
	}
	return nil
}
