package catalogpdf

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kitdoo/tomlights/internal/entities"

	_ "embed"
)

// srJSON is a copy of web/i18n/locales/sr.json, the site's texts, so the
// catalog and the site say the same things; TestTextsInSync keeps it equal to
// the original (make catalog-texts copies it).
//
//go:embed assets/sr.json
var srJSON []byte

type term struct {
	Term string `json:"term"`
	Text string `json:"text"`
}

type aboutSection struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Paragraphs []string `json:"paragraphs"`
	Items      []term   `json:"items"`
	Steps      []string `json:"steps"`
	Note       string   `json:"note"`
}

// texts is the slice of the site's texts the catalog prints.
type texts struct {
	Nav struct {
		Katalog string `json:"katalog"`
	} `json:"nav"`
	Sistem struct {
		Heading string            `json:"heading"`
		Text    string            `json:"text"`
		Images  map[string]string `json:"images"`
	} `json:"sistem"`
	About struct {
		Title    string         `json:"title"`
		Lead     string         `json:"lead"`
		Sections []aboutSection `json:"sections"`
	} `json:"about"`
	Katalog struct {
		Categories map[string]string `json:"categories"`
	} `json:"katalog"`
	Print struct {
		Common struct {
			Website   string `json:"website"`
			Phone     string `json:"phone"`
			Email     string `json:"email"`
			Address   string `json:"address"`
			Instagram string `json:"instagram"`
		} `json:"common"`
		Cenovnik struct {
			Title     string   `json:"title"`
			ValidFrom string   `json:"validFrom"`
			SKU       string   `json:"sku"`
			Variant   string   `json:"variant"`
			PriceVat  string   `json:"priceVat"`
			PriceNet  string   `json:"priceNet"`
			OnRequest string   `json:"onRequest"`
			Currency  string   `json:"currency"`
			Notes     []string `json:"notes"`
		} `json:"cenovnik"`
		Katalog struct {
			Eyebrow  string `json:"eyebrow"`
			Title    string `json:"title"`
			Lead     string `json:"lead"`
			TocTitle string `json:"tocTitle"`
			Toc      struct {
				System  string `json:"system"`
				Control string `json:"control"`
				Cases   string `json:"cases"`
				Contact string `json:"contact"`
			} `json:"toc"`
			Facts []struct {
				Value string `json:"value"`
				Label string `json:"label"`
			} `json:"facts"`
			SystemTitle   string            `json:"systemTitle"`
			ControlTitle  string            `json:"controlTitle"`
			ControlLead   string            `json:"controlLead"`
			ControlItems  []term            `json:"controlItems"`
			ControlNote   string            `json:"controlNote"`
			CategoryIntro map[string]string `json:"categoryIntro"`
			OnRequest     struct {
				Eyebrow string `json:"eyebrow"`
				Title   string `json:"title"`
				Lead    string `json:"lead"`
				Lines   []struct {
					Title string   `json:"title"`
					Text  string   `json:"text"`
					Items []string `json:"items"`
				} `json:"lines"`
				Note string `json:"note"`
			} `json:"onRequest"`
			CasesTitle string `json:"casesTitle"`
			CasesLead  string `json:"casesLead"`
			Photo      string `json:"photo"`
			Cases      []struct {
				ID      string   `json:"id"`
				Title   string   `json:"title"`
				Address string   `json:"address"`
				Text    string   `json:"text"`
				Facts   []string `json:"facts"`
			} `json:"cases"`
			ExampleOrder struct {
				Title   string `json:"title"`
				Lead    string `json:"lead"`
				Columns struct {
					Item string `json:"item"`
					SKU  string `json:"sku"`
					Qty  string `json:"qty"`
				} `json:"columns"`
				Unit   string `json:"unit"`
				Groups []struct {
					Title string `json:"title"`
					Items []struct {
						Name string `json:"name"`
						SKU  string `json:"sku"`
						Qty  string `json:"qty"`
					} `json:"items"`
				} `json:"groups"`
				Note string `json:"note"`
			} `json:"exampleOrder"`
			ContactTitle  string   `json:"contactTitle"`
			ContactLead   string   `json:"contactLead"`
			ContactPoints []string `json:"contactPoints"`
			ContactNote   string   `json:"contactNote"`
		} `json:"katalog"`
	} `json:"print"`
}

func loadTexts() (*texts, error) {
	var t texts
	if err := json.Unmarshal(srJSON, &t); err != nil {
		return nil, fmt.Errorf("parse catalog texts: %w", err)
	}
	return &t, nil
}

// section is one "O sistemu" section by id (empty when missing).
func (t *texts) section(id string) aboutSection {
	for _, s := range t.About.Sections {
		if s.ID == id {
			return s
		}
	}
	return aboutSection{}
}

// fill replaces {name} placeholders (vue-i18n named interpolation).
func fill(s string, args map[string]string) string {
	for k, v := range args {
		s = strings.ReplaceAll(s, "{"+k+"}", v)
	}
	return s
}

// CategoryTitles are the site's category names ("Svetiljke", …), for other
// printouts that group products like the catalog.
func CategoryTitles() (map[entities.ProductCategory]string, error) {
	t, err := loadTexts()
	if err != nil {
		return nil, err
	}
	out := make(map[entities.ProductCategory]string, len(categoryKeys))
	for c, key := range categoryKeys {
		out[c] = t.Katalog.Categories[key]
	}
	return out, nil
}
