//go:build windows

package windows

import "gile/internal/platform"

// Browsers has a line for each browser. To add one, look for a folder named
// "User Data" (Chromium) or "Profiles" (Firefox) in %LocalAppData%.
func (System) Browsers() []platform.Browser {
	return []platform.Browser{
		chromium("Google Chrome", `Google\Chrome\User Data`),
		chromium("Google Chrome Beta", `Google\Chrome Beta\User Data`),
		chromium("Google Chrome Dev", `Google\Chrome Dev\User Data`),
		chromium("Google Chrome Canary", `Google\Chrome SxS\User Data`),
		chromium("Chromium", `Chromium\User Data`),
		chromium("Microsoft Edge", `Microsoft\Edge\User Data`),
		chromium("Microsoft Edge Beta", `Microsoft\Edge Beta\User Data`),
		chromium("Microsoft Edge Dev", `Microsoft\Edge Dev\User Data`),
		chromium("Microsoft Edge Canary", `Microsoft\Edge SxS\User Data`),
		chromium("Brave", `BraveSoftware\Brave-Browser\User Data`),
		chromium("Brave Beta", `BraveSoftware\Brave-Browser-Beta\User Data`),
		chromium("Brave Nightly", `BraveSoftware\Brave-Browser-Nightly\User Data`),
		opera("Opera", `Opera Software\Opera Stable`),
		opera("Opera GX", `Opera Software\Opera GX Stable`),
		chromium("Vivaldi", `Vivaldi\User Data`),
		chromium("Arc", `Packages\TheBrowserCompany.Arc_*\LocalCache\Local\Arc\User Data`),
		chromium("Comet", `Perplexity\Comet\User Data`),
		chromium("Helium", `imput\Helium\User Data`),
		chromium("Thorium", `Thorium\User Data`),
		chromium("Iridium", `Iridium\User Data`),
		chromium("Yandex Browser", `Yandex\YandexBrowser\User Data`),
		chromium("Naver Whale", `Naver\Naver Whale\User Data`),
		chromium("Epic Privacy Browser", `Epic Privacy Browser\User Data`),
		chromium("Avast Secure Browser", `AVAST Software\Browser\User Data`),
		chromium("AVG Secure Browser", `AVG\Browser\User Data`),
		chromium("Cent Browser", `CentBrowser\User Data`),
		chromium("Slimjet", `Slimjet\User Data`),

		firefox("Mozilla Firefox", `Mozilla\Firefox\Profiles`),
		firefox("Zen", `zen\Profiles`),
		firefox("LibreWolf", `librewolf\Profiles`),
		firefox("Waterfox", `Waterfox\Profiles`),
		firefox("Floorp", `Floorp\Profiles`),
		firefox("Pale Moon", `Moonchild Productions\Pale Moon\Profiles`),
		firefox("SeaMonkey", `Mozilla\SeaMonkey\Profiles`),
	}
}

func chromium(name, folder string) platform.Browser {
	return platform.Browser{Name: name, Engine: platform.Chromium, CacheFolder: local(folder), DataFolder: local(folder)}
}

// opera is made with Chromium, but keeps its data apart.
func opera(name, folder string) platform.Browser {
	return platform.Browser{Name: name, Engine: platform.Chromium, CacheFolder: local(folder), DataFolder: roaming(folder)}
}

func firefox(name, folder string) platform.Browser {
	return platform.Browser{Name: name, Engine: platform.Firefox, CacheFolder: local(folder), DataFolder: roaming(folder)}
}
