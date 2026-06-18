package seed

import "time"

// We use local structs here to decouple from Prisma's generated types.
// The seeder will map these into Prisma create calls.

type AirportData struct {
	Code        string
	City        string
	Country     string
	AirportName string
}

var Airports = []AirportData{
	{"BKK", "Bangkok", "Thailand", "Suvarnabhumi Airport"},
	{"NRT", "Tokyo", "Japan", "Narita International Airport"},
	{"LHR", "London", "United Kingdom", "Heathrow Airport"},
	{"SYD", "Sydney", "Australia", "Sydney Airport"},
}

type TrendingData struct {
	FromCity    string
	ToCity      string
	ToCode      string
	Image       string
	TravelClass string
	Price       int
	Currency    string
	StartDate   time.Time
	EndDate     time.Time
}

var TrendingDestinations = []TrendingData{
	{
		FromCity:    "Bangkok",
		ToCity:      "Tokyo",
		ToCode:      "NRT",
		Image:       "https://example.com/tokyo.jpg",
		TravelClass: "Economy",
		Price:       50000, // 500.00
		Currency:    "USD",
		StartDate:   time.Now().AddDate(0, 1, 0),
		EndDate:     time.Now().AddDate(0, 1, 14),
	},
	{
		FromCity:    "Bangkok",
		ToCity:      "London",
		ToCode:      "LHR",
		Image:       "https://example.com/london.jpg",
		TravelClass: "Business",
		Price:       250000,
		Currency:    "USD",
		StartDate:   time.Now().AddDate(0, 2, 0),
		EndDate:     time.Now().AddDate(0, 2, 10),
	},
}

type OfferData struct {
	Title       string
	Description string
	Image       string
	CtaText     string
	CtaLink     string
	Category    string
}

var Offers = []OfferData{
	{"Summer Sale", "Up to 30% off on selected destinations", "https://example.com/summer.jpg", "Book Now", "/offers/summer", "Promotion"},
	{"Royal Orchid Plus", "Earn double miles this month", "https://example.com/rop.jpg", "Learn More", "/rop", "Loyalty"},
}

type LifestyleData struct {
	Title       string
	Excerpt     string
	Image       string
	PublishDate time.Time
	ReadTime    string
	Link        string
}

var LifestylePosts = []LifestyleData{
	{"Top 10 Cafes in Tokyo", "Discover the best coffee spots in the heart of Japan.", "https://example.com/cafe.jpg", time.Now().AddDate(0, 0, -5), "5 min", "/blog/tokyo-cafes"},
	{"Packing for Europe", "Essential tips for a hassle-free European adventure.", "https://example.com/packing.jpg", time.Now().AddDate(0, 0, -10), "8 min", "/blog/europe-packing"},
}
