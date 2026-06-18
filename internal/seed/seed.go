package seed

import (
	"context"
	"log"

	"github.com/thanawat-code/potential-octo-potato/internal/db"
	prismadb "github.com/thanawat-code/potential-octo-potato/prisma/db"
)

// Run executes the idempotent seed logic.
// It checks row counts before inserting to ensure it's safe to run on every startup.
func Run(dbClient *db.Client) error {
	ctx := context.Background()

	// Seed Airports
	airportCount, err := dbClient.Prisma.Airport.FindMany().Count().Exec(ctx)
	if err != nil {
		return err
	}
	if airportCount == 0 {
		log.Println("Seeding airports...")
		for _, a := range Airports {
			_, err := dbClient.Prisma.Airport.CreateOne(
				prismadb.Airport.Code.Set(a.Code),
				prismadb.Airport.City.Set(a.City),
				prismadb.Airport.Country.Set(a.Country),
				prismadb.Airport.AirportName.Set(a.AirportName),
			).Exec(ctx)
			if err != nil {
				return err
			}
		}
	} else {
		log.Printf("Airports already seeded (%d records found)", airportCount)
	}

	// Seed Trending Destinations
	trendingCount, err := dbClient.Prisma.TrendingDestination.FindMany().Count().Exec(ctx)
	if err != nil {
		return err
	}
	if trendingCount == 0 {
		log.Println("Seeding trending destinations...")
		for _, t := range TrendingDestinations {
			_, err := dbClient.Prisma.TrendingDestination.CreateOne(
				prismadb.TrendingDestination.FromCity.Set(t.FromCity),
				prismadb.TrendingDestination.ToCity.Set(t.ToCity),
				prismadb.TrendingDestination.ToCode.Set(t.ToCode),
				prismadb.TrendingDestination.Image.Set(t.Image),
				prismadb.TrendingDestination.TravelClass.Set(t.TravelClass),
				prismadb.TrendingDestination.Price.Set(t.Price),
				prismadb.TrendingDestination.Currency.Set(t.Currency),
				prismadb.TrendingDestination.StartDate.Set(t.StartDate),
				prismadb.TrendingDestination.EndDate.Set(t.EndDate),
			).Exec(ctx)
			if err != nil {
				return err
			}
		}
	} else {
		log.Printf("Trending destinations already seeded (%d records found)", trendingCount)
	}

	// Seed Offers
	offerCount, err := dbClient.Prisma.Offer.FindMany().Count().Exec(ctx)
	if err != nil {
		return err
	}
	if offerCount == 0 {
		log.Println("Seeding offers...")
		for _, o := range Offers {
			_, err := dbClient.Prisma.Offer.CreateOne(
				prismadb.Offer.Title.Set(o.Title),
				prismadb.Offer.Description.Set(o.Description),
				prismadb.Offer.Image.Set(o.Image),
				prismadb.Offer.CtaText.Set(o.CtaText),
				prismadb.Offer.CtaLink.Set(o.CtaLink),
				prismadb.Offer.Category.Set(o.Category),
			).Exec(ctx)
			if err != nil {
				return err
			}
		}
	} else {
		log.Printf("Offers already seeded (%d records found)", offerCount)
	}

	// Seed Lifestyle
	lifestyleCount, err := dbClient.Prisma.Lifestyle.FindMany().Count().Exec(ctx)
	if err != nil {
		return err
	}
	if lifestyleCount == 0 {
		log.Println("Seeding lifestyle posts...")
		for _, l := range LifestylePosts {
			_, err := dbClient.Prisma.Lifestyle.CreateOne(
				prismadb.Lifestyle.Title.Set(l.Title),
				prismadb.Lifestyle.Excerpt.Set(l.Excerpt),
				prismadb.Lifestyle.Image.Set(l.Image),
				prismadb.Lifestyle.PublishDate.Set(l.PublishDate),
				prismadb.Lifestyle.ReadTime.Set(l.ReadTime),
				prismadb.Lifestyle.Link.Set(l.Link),
			).Exec(ctx)
			if err != nil {
				return err
			}
		}
	} else {
		log.Printf("Lifestyle posts already seeded (%d records found)", lifestyleCount)
	}

	return nil
}
