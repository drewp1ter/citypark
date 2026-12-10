package content

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/pressly/goose/v3"

	"github.com/drewp1ter/citypark-go/internal/auth"
	"github.com/drewp1ter/citypark-go/internal/clock"
	"github.com/drewp1ter/citypark-go/internal/testutil"
	"github.com/drewp1ter/citypark-go/internal/upload"
	"github.com/drewp1ter/citypark-go/migrations"
)

const (
	restaurantSeedBlocks = 32
	seededBlocks         = 46 + 55 + restaurantSeedBlocks
	seededPages          = 3
)

// seededDB uses an isolated schema so imported site content cannot override migration defaults.
func seededDB(t *testing.T) (*sqlx.DB, *upload.Storage) {
	t.Helper()
	return testutil.NewContentDB(t), upload.NewStorage(t.TempDir(), testBase)
}

func TestSeedBlocks(t *testing.T) {
	db, uploads := seededDB(t)
	tokens := auth.NewTokens("test-secret", time.Hour, clock.Fixed(time.Date(2026, 10, 22, 12, 0, 0, 0, time.UTC)))
	r := chi.NewRouter()
	NewHandler(db, uploads, tokens).Routes(r)

	rec := testutil.DoJSON(t, r, http.MethodGet, "/content/blocks", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body)
	}
	var blocks []map[string]any
	testutil.Decode(t, rec, &blocks)
	if len(blocks) != seededBlocks {
		t.Fatalf("got %d blocks, want %d", len(blocks), seededBlocks)
	}
	byKey := map[string]map[string]any{}
	for _, b := range blocks {
		byKey[b["key"].(string)] = b
	}

	text := byKey["home.hero.lead"]
	if text["type"] != "text" || text["page"] != "home" || text["section"] != "Первый экран" ||
		text["label"] != "Подзаголовок" || text["maxLength"] != float64(200) ||
		text["value"] != "Всё в одном месте — у Городского парка. Европейская и японская кухня, 12 номеров «Люкс»." {
		t.Errorf("home.hero.lead = %v", text)
	}

	lines := byKey["hotel.quick-facts"]
	wantLines := []any{
		"Заезд 24/7, выезд до 12:00",
		"Наличные или карта, без предоплаты",
		"Без животных · не курить (штраф {{smokingFine}})",
	}
	if lines["type"] != "lines" || lines["page"] != "hotel" || !reflect.DeepEqual(lines["value"], wantLines) {
		t.Errorf("hotel.quick-facts = %v", lines)
	}

	image := byKey["hotel.extras.photo"]
	wantImage := map[string]any{"url": uploads.Public("/images/hotel-park.jpg"), "alt": "Гостиница среди деревьев", "position": ""}
	if image["type"] != "image" || !reflect.DeepEqual(image["image"], wantImage) {
		t.Errorf("hotel.extras.photo = %v, want image %v", image, wantImage)
	}

	rich := byKey["hotel.rules.2.text"]
	wantRich := "<p>До 6&nbsp;ч — {{lateCheckoutPerHour}}/час · 6–12&nbsp;ч — половина суток · 12–24&nbsp;ч — сутки.</p>"
	if rich["type"] != "richtext" || rich["value"] != wantRich {
		t.Errorf("hotel.rules.2.text = %v", rich)
	}

	// Filled from the old site by migration 00011 (it was an empty richtext before).
	guest := byKey["hotel.guest-info.2.text"]
	if guest["type"] != "richtext" || guest["maxLength"] != float64(6000) ||
		!strings.HasPrefix(guest["value"].(string), "<ul>\n<li>«Люкс»* — 8 000 ₽</li>") {
		t.Errorf("hotel.guest-info.2.text = %v, want the filled richtext", guest)
	}
}

func TestSeedBlocksValid(t *testing.T) {
	db, uploads := seededDB(t)
	blocks, err := NewStore(db).List(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != seededBlocks {
		t.Fatalf("got %d blocks, want %d", len(blocks), seededBlocks)
	}
	for _, b := range blocks {
		var in valueInput
		switch b.Type {
		case TypeText, TypeRichtext:
			raw, _ := json.Marshal(b.TextValue)
			in.Value = raw
		case TypeLines:
			lines := []string{}
			if b.TextValue != "" {
				lines = strings.Split(b.TextValue, "\n")
			}
			raw, _ := json.Marshal(lines)
			in.Value = raw
		case TypeImage:
			in.Image = &imageInput{URL: b.ImageURL, Alt: b.ImageAlt, Position: b.ImagePosition}
			in.uploads = uploads
		}
		got, err := validateValue(b, in)
		if err != nil {
			t.Errorf("%s: its own value is rejected: %v", b.Key, err)
			continue
		}
		// The sanitizer turns &nbsp; into a literal no-break space, so a richtext value is only checked for acceptance.
		if (b.Type == TypeText || b.Type == TypeLines) && got != b.TextValue {
			t.Errorf("%s: validated value %q differs from the stored %q", b.Key, got, b.TextValue)
		}
	}
}

func TestRestaurantSeedBlocks(t *testing.T) {
	db, uploads := seededDB(t)
	router := chi.NewRouter()
	NewHandler(db, uploads, nil).Routes(router)

	rec := testutil.DoJSON(t, router, http.MethodGet, "/content/blocks?page=restaurant", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body)
	}
	var blocks []blockResponse
	testutil.Decode(t, rec, &blocks)
	if len(blocks) != restaurantSeedBlocks {
		t.Fatalf("got %d restaurant blocks, want %d", len(blocks), restaurantSeedBlocks)
	}
	for _, block := range blocks {
		if block.Page != "restaurant" || !strings.HasPrefix(block.Key, "restaurant.") {
			t.Errorf("unexpected restaurant block: %+v", block)
		}
	}
	title := blocks[0]
	if title.Key != "restaurant.hero.title" || title.Type != TypeLines ||
		!reflect.DeepEqual(title.Value, []any{"Ресторан", "и летнее", "кафе"}) {
		t.Errorf("first block = %+v, want hero title", title)
	}
	hall := blocks[3]
	if hall.Key != "restaurant.hero.hall-photo" || hall.Type != TypeImage || hall.Image == nil ||
		hall.Image.URL != "/images/restaurant-hall.jpg" || hall.Image.Alt != "Зал ресторана" {
		t.Errorf("fourth block = %+v, want hall photo", hall)
	}
	if blocks[15].Section != "Ресторан и летнее кафе" || blocks[24].Section != "Банкеты" ||
		blocks[len(blocks)-1].Key != "restaurant.banquets.corporate-text" {
		t.Error("restaurant blocks are out of section order")
	}
}

func TestRestaurantContentMigration(t *testing.T) {
	db, _ := seededDB(t)
	ctx := t.Context()
	provider, err := goose.NewProvider(goose.DialectPostgres, db.DB, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(ctx, 47); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE content_blocks SET text_value = 'Edited' WHERE key = 'home.hero.lead'`); err != nil {
		t.Fatal(err)
	}
	check := func(wantRestaurant int) {
		t.Helper()
		var restaurant, other int
		err := db.QueryRowContext(ctx, `SELECT count(*) FILTER (WHERE page = 'restaurant'),
			count(*) FILTER (WHERE page <> 'restaurant') FROM content_blocks`).Scan(&restaurant, &other)
		if err != nil || restaurant != wantRestaurant || other != seededBlocks-restaurantSeedBlocks {
			t.Fatalf("restaurant blocks = %d, other blocks = %d, error = %v", restaurant, other, err)
		}
		var home string
		if err := db.GetContext(ctx, &home, `SELECT text_value FROM content_blocks WHERE key = 'home.hero.lead'`); err != nil || home != "Edited" {
			t.Fatalf("homepage edit = %q, error = %v", home, err)
		}
	}
	check(0)
	if _, err := provider.Up(ctx); err != nil {
		t.Fatal(err)
	}
	check(restaurantSeedBlocks)
	if _, err := provider.DownTo(ctx, 47); err != nil {
		t.Fatal(err)
	}
	check(0)
}

func TestSeedKeysUnique(t *testing.T) {
	db, _ := seededDB(t)
	var pages, rows, keys int
	err := db.QueryRow(`SELECT count(DISTINCT page), count(*), count(DISTINCT key) FROM content_blocks`).
		Scan(&pages, &rows, &keys)
	if err != nil {
		t.Fatal(err)
	}
	if pages != seededPages {
		t.Errorf("pages = %d, want %d", pages, seededPages)
	}
	if rows != seededBlocks || keys != rows {
		t.Errorf("rows = %d, distinct keys = %d, want %d of both", rows, keys, seededBlocks)
	}
	var badSort int
	err = db.Get(&badSort, `SELECT count(*) FROM (SELECT page, sort FROM content_blocks GROUP BY page, sort
		HAVING count(*) > 1) d`)
	if err != nil {
		t.Fatal(err)
	}
	if badSort != 0 {
		t.Errorf("%d (page, sort) pairs are used twice", badSort)
	}
}
