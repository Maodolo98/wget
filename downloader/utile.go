package downloader

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// RateLimitedReader pour limiter la vitesse de téléchargement
type RateLimitedReader struct {
	reader io.ReadCloser
	limit  int64 // Bytes per second
}

// Variable pour vérifier si le mode arrière-plan est activé
var IsBackgroundMode bool

func (r *RateLimitedReader) Read(p []byte) (n int, err error) {
	start := time.Now()
	n, err = r.reader.Read(p)
	if n > 0 && r.limit > 0 {
		expectedDuration := time.Duration(n) * time.Second / time.Duration(r.limit)
		time.Sleep(expectedDuration - time.Since(start))
	}
	return n, err
}

func (r *RateLimitedReader) Close() error {
	return r.reader.Close()
}

// Résout les chemins relatifs (avec ~)
func ResolvePath(path string) (string, error) {
	if strings.HasPrefix(path, "~/") {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(homeDir, path[2:]), nil
	}
	return filepath.Abs(path)
}
func DisplayProgressBar(current, total int64) {
	if IsBackgroundMode {
		return // Pas de barre de progression en mode arrière-plan
	}

	if total <= 0 {
		fmt.Printf("\rTéléchargé : %d octets", current)
		return
	}

	if current < 0 {
		current = 0
	}
	if current > total {
		current = total
	}

	percent := float64(current) / float64(total) * 100
	barLength := 50
	progress := int(percent / (100 / float64(barLength)))
	fmt.Printf("\r[%s%s] %.2f%%", strings.Repeat("█", progress), strings.Repeat(" ", barLength-progress), percent)

	if current == total {
		fmt.Println("\nTéléchargement terminé.")
	}
}


// Télécharge un fichier unique
func DownloadFile(url, filepath string, rateLimit int64) error {
	startTime := time.Now()
	log.Printf("Début à %s\n", startTime.Format("2006-01-02 15:04:05"))

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("Erreur lors de la création de la requête HTTP : %v", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("Erreur lors de la requête HTTP : %v", err)
	}
	defer resp.Body.Close()

	// Ajouter un log pour indiquer que la réponse est reçue avec le statut
	log.Printf("Status %d %s\n", resp.StatusCode, http.StatusText(resp.StatusCode))

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Erreur : statut HTTP %d", resp.StatusCode)
	}

	log.Printf("Téléchargement de %s\n", url)
	log.Printf("Fichier sauvegardé sous %s\n", filepath)
	contentLength := resp.ContentLength
	log.Printf("Taille du contenu : %d [~%.2fMB]\n", contentLength, float64(contentLength)/1024/1024)

	out, err := os.Create(filepath)

	if err != nil {
		return fmt.Errorf("Erreur lors de la création du fichier : %v", err)
	}
	defer out.Close()

	reader := resp.Body
	if rateLimit > 0 {
		reader = &RateLimitedReader{reader: resp.Body, limit: rateLimit}
	}

	var totalRead int64
	buf := make([]byte, 32*1024)
	for {
		n, err := reader.Read(buf)
		if n > 0 {
			if _, err := out.Write(buf[:n]); err != nil {
				return fmt.Errorf("Erreur lors de l'écriture dans le fichier : %v", err)
			}
			totalRead += int64(n)
			DisplayProgressBar(totalRead, contentLength)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("Erreur lors du téléchargement : %v", err)
		}
	}

	fmt.Println("\nTéléchargement terminé.")
	log.Printf("Terminé à %s\n", time.Now().Format("2006-01-02 15:04:05"))
	return nil
}

// Lit les URLs d'un fichier
func ReadUrlsFromFile(filename string) ([]string, error) {
	var urls []string
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		urls = append(urls, strings.TrimSpace(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return urls, nil
}

// Télécharge plusieurs fichiers de manière asynchrone
func DownloadFilesAsync(urls []string, outputDir string, rateLimit int64) {
	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()

			filename := filepath.Base(url)
			filepath := filepath.Join(outputDir, filename)

			err := DownloadFile(url, filepath, rateLimit)
			if err != nil {
				log.Printf("Échec du téléchargement pour %s : %v\n", url, err)
			}
		}(url)
	}

	wg.Wait()
	fmt.Println("Tous les téléchargements sont terminés.")
}

// Analyse la limite de vitesse
func ParseRateLimit(rateLimitStr string) (int64, error) {
	unit := rateLimitStr[len(rateLimitStr)-1]
	rate, err := strconv.ParseInt(rateLimitStr[:len(rateLimitStr)-1], 10, 64)
	if err != nil {
		return 0, err
	}

	switch unit {
	case 'k', 'K':
		return rate * 1024, nil
	case 'M':
		return rate * 1024 * 1024, nil
	default:
		return 0, fmt.Errorf("Unité inconnue: %v", unit)
	}
}