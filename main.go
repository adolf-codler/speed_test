package main // {{{

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)


const (
	downloadURL = "https://speed.cloudflare.com/__down?bytes=10000000"
	uploadURL   = "https://speed.cloudflare.com/__up"
	pingUrl = "https://www.google.com/generate_204"
)

var client = &http.Client{
	Timeout: 60 * time.Second,
}

type Result struct{
	Ping     float64
	Download float64
	Upload   float64
}// }}}

func main(){// {{{
	res, err := runSpeedTest()
	if err!=nil{
		log.Fatalln(err)
	}
	fmt.Printf("Download: %.2f | Upload: %.2f | Ping: %.2f", res.Download, res.Upload, res.Ping)
	
}// }}}

func runSpeedTest() (Result, error){// {{{
	var result Result
	var err error
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		var ping time.Duration
		defer wg.Done()
		ping, err = measurePing()
		result.Ping = float64(ping.Microseconds()) / 1000
	}()
	go func() {
		defer wg.Done()
		result.Download, err = measureDownload()
	}()
	go func() {
		defer wg.Done()
		result.Upload, err= measureUpload()
	}()
	wg.Wait()
	if err!=nil{
		return Result{}, fmt.Errorf("%v",err)
	}
	return result, nil
}// }}}

func measureDownload()(float64, error){// {{{
    fmt.Println("Testing download speed...")
    req, err := http.NewRequest(
        http.MethodGet,
        downloadURL,
        nil,
    )
    if err != nil {
        return 0,  fmt.Errorf("[D] Request error:", err)
    }

    req.Header.Set("User-Agent", "curl/8.7.1")
    req.Header.Set("Accept", "*/*")

    start := time.Now()

    resp, err := client.Do(req)

    if err != nil {
        return 0, fmt.Errorf("[D] Download error:", err)
    }

    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        body, _ := io.ReadAll(resp.Body)

        return 0, fmt.Errorf(
            "HTTP Status: %s | Response: %s",
            resp.Status,
            string(body),
        )

    }

    size, err := io.Copy(io.Discard, resp.Body)

    if err != nil {
        return 0 ,fmt.Errorf("Download read error:", err)
    }

    elapsed := time.Since(start).Seconds()

    speed := float64(size) * 8 / elapsed / 1_000_000

    fmt.Printf("Downloaded: %d bytes\n", size)
    fmt.Printf("Time: %.2f seconds\n", elapsed)

    return speed, nil
}// }}}

func measureUpload()(float64, error) {// {{{
	fmt.Println("Testing upload speed...")
	data := bytes.Repeat([]byte("A"), 10*1024*1024)
	start := time.Now()
	resp, err := client.Post(
		uploadURL,
		"application/octet-stream",
		bytes.NewReader(data),
	)
	if err != nil {
		return 0, fmt.Errorf("[U], Upload error:", err)
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	elapsed := time.Since(start).Seconds()
	speed := (float64(len(data)) * 8) / elapsed / 1_000_000
	return speed, nil
}// }}}

func measurePing()(time.Duration, error){// {{{
	fmt.Println("Testing ping...")
	start := time.Now()
	resp, err := client.Get(pingUrl)
	if err != nil {
		return 0, fmt.Errorf("Ping error:", err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	return time.Since(start), nil
}// }}}
