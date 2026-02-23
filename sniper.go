package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/valyala/fasthttp"
)

// --- AYARLAR ---
const (
	MyToken   = "BURAYA_HESAP_TOKENINI_YAZ"
	MyGuildID = "BURAYA_HEDEF_SUNUCU_ID_YAZ" // URL'nin çekileceği sunucu
)

// URL'yi hesaba katan "Vurucu" fonksiyon
func claimVanity(url string, client *fasthttp.Client) {
	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseRequest(req)
	defer fasthttp.ReleaseResponse(resp)

	endpoint := fmt.Sprintf("https://discord.com/api/v10/guilds/%s/vanity-url", MyGuildID)
	req.SetRequestURI(endpoint)
	req.Header.SetMethod("PATCH")
	req.Header.Set("Authorization", MyToken)
	req.Header.SetContentType("application/json")

	// JSON Gövdesi
	body := fmt.Sprintf(`{"code": "%s"}`, url)
	req.SetBodyString(body)

	if err := client.Do(req, resp); err != nil {
		fmt.Printf("[!] %s kapma hatası: %v\n", url, err)
		return
	}

	if resp.StatusCode() == 200 {
		fmt.Printf("\n[✅] BAŞARILI! URL KAPILDI: discord.gg/%s\n", url)
	} else {
		fmt.Printf("[❌] %s alınamadı. Hata Kodu: %d | Body: %s\n", url, resp.StatusCode(), resp.Body())
	}
}

// URL'nin boşta olup olmadığını kontrol eden "Gözcü" fonksiyon
func worker(url string, client *fasthttp.Client, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		req := fasthttp.AcquireRequest()
		resp := fasthttp.AcquireResponse()
		
		req.SetRequestURI("https://discord.com/api/v10/invites/" + url)
		req.Header.SetMethod("GET")
		req.Header.Set("Authorization", MyToken)

		err := client.Do(req, resp)
		
		// 404 = URL Boşta demektir
		if err == nil && resp.StatusCode() == 404 {
			fmt.Printf("[!] %s BOŞA DÜŞTÜ! Saldırılıyor...\n", url)
			claimVanity(url, client)
			fasthttp.ReleaseRequest(req)
			fasthttp.ReleaseResponse(resp)
			return // URL alındığı için bu işçi durur
		}

		fasthttp.ReleaseRequest(req)
		fasthttp.ReleaseResponse(resp)

		// Discord banlamasın diye küçük bir bekleme (ms bazında ayarlanabilir)
		time.Sleep(750 * time.Millisecond) 
	}
}

func main() {
	var wg sync.WaitGroup
	
	// Yüksek performanslı client ayarı
	client := &fasthttp.Client{
		MaxConnsPerHost: 2000,
		ReadTimeout:     2 * time.Second,
		WriteTimeout:    2 * time.Second,
	}

	fmt.Println("🚀 1900-1999 Arası İzleme Başlatıldı...")

	// 1900-1999 arası her URL için ayrı bir işçi (goroutine) başlat
	for i := 1900; i <= 1999; i++ {
		wg.Add(1)
		urlStr := fmt.Sprintf("%d", i)
		go worker(urlStr, client, &wg)
	}

	wg.Wait()
}
