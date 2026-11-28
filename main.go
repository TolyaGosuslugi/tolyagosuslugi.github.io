package main

import (
	"log"

	"math/rand"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/gofiber/template/html/v3"
)

func main() {
	engine := html.New("./views", ".html")

	app := fiber.New(fiber.Config{
		TrustProxy:  true,
		ProxyHeader: fiber.HeaderXForwardedFor,
		TrustProxyConfig: fiber.TrustProxyConfig{
			Proxies: []string{"127.0.0.1"},
		},

		Views: engine,

		BodyLimit: 50 * 1024 * 1024,
	})

	app.Use(logger.New())

	app.Get("/*", static.New("./public"))

	// home
	app.Get("/", func(c fiber.Ctx) error {
		// list struct for friends banners etc
		type List struct {
			Name  string
			Link  string
			Pfp   string
		}

		//get random num for pfp
		random := rand.Intn(2) + 1 //1 or 2
		
		return c.Render("index", fiber.Map{
			"Title": "home",
			"AvatarNum": random,
			"Friends": []List{
				{ Name: "lumihepott", Link: "https://lumi.hepott.moe", Pfp: "https://lumi.hepott.moe/img/pfp.webp" },
				{ Name: "Meltude", Link: "https://meltu.de", Pfp: "https://meltu.de/img/root/pfp.webp" },
				{ Name: "alloc4tor", Link: "https://allocator.pages.gay", Pfp: "https://allocator.pages.gay/img/avatar.webp" },
				{ Name: "OctoBanon", Link: "https://octobanon.com", Pfp: "https://avatars.githubusercontent.com/u/82901151" },
				{ Name: "ShadowCj", Link: "https://shadowcj.site", Pfp: "https://avatars.githubusercontent.com/u/155315982" },
			},
			"Banners": []List{
				{ Link: "https://lumi.hepott.moe", Pfp: "https://lumi.hepott.moe/img/88x31.webp" },
				{ Link: "https://meltu.de", Pfp: "https://meltu.de/img/root/MeltingAsh.webp" },
				{ Link: "https://tolya1337.ru", Pfp: "https://tolya1337.ru/img/88x31-previous.webp" },
				{ Link: "https://salfetkk.fun", Pfp: "https://salfetkk.fun/88x31.png" },
				{ Link: "https://hirasawa.ru", Pfp: "https://hirasawa.ru/img/88x31.gif" },
			},
		}, "layouts/main")
	})

	// faq
	app.Get("/faq", func(c fiber.Ctx) error {
		return c.Render("faq", fiber.Map{
			"Title": "faq",
		}, "layouts/main")
	})

	// donate
	app.Get("/donate", func(c fiber.Ctx) error {
		type List struct {
			Titles    []string
			Links     []string
			Addresses []string
		}
		
		return c.Render("donate", fiber.Map{
			"Title": "donate",
			"Donate": []List{
				{ Titles: []string{"DonationAlerts"}, Links: []string{"https://dalink.to/tolyagosuslugi"} },
				{ Titles: []string{"Litecoin"}, Addresses: []string{"ltc1qvhp0czgdyxlgj63uqa4x7zlem9y2vs7x7vuw54"} },
				{ Titles: []string{"GRAM (Ton)"}, Addresses: []string{"UQADLaI_KqawV3Y8yfXZJXTR1cI---zLH_U_GRm8UWQlvjV8", "UQDWO3EfVfCS9OGenZdQEaoV9OIrwolXXMxG4lFJdP5hJMWr"} },
				{ Titles: []string{"Ethereum (ERC20)", "USDT (BEP20 / ERC20)"}, Addresses: []string{"0x1c9375cdd26a33d283278f6196ac986d60fafd0f"} },
			},
		}, "layouts/main")
	})

	app.Use(func(c fiber.Ctx) error {
		return c.SendFile("./public/404.html")
	})

	log.Fatal(app.Listen("127.0.0.1:7014"))
}