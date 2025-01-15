package downloader

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"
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
	fmt.Printf("Début à %s\n", startTime.Format("2006-01-02 15:04:05"))

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("erreur lors de la création de la requête HTTP : %v", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("erreur lors de la requête HTTP : %v", err)
	}
	defer resp.Body.Close()

	// Ajouter un log pour indiquer que la réponse est reçue avec le statut
	fmt.Printf("Status %d %s\n", resp.StatusCode, http.StatusText(resp.StatusCode))

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("erreur : statut HTTP %d", resp.StatusCode)
	}

	fmt.Printf("Téléchargement de %s\n", url)
	fmt.Printf("Fichier sauvegardé sous %s\n", filepath)
	contentLength := resp.ContentLength
	fmt.Printf("Taille du contenu : %d [~%.2fMB]\n", contentLength, float64(contentLength)/1024/1024)

	out, err := os.Create(filepath)

	if err != nil {
		return fmt.Errorf("erreur lors de la création du fichier : %v", err)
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
				return fmt.Errorf("erreur lors de l'écriture dans le fichier : %v", err)
			}
			totalRead += int64(n)
			DisplayProgressBar(totalRead, contentLength)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("erreur lors du téléchargement : %v", err)
		}
	}

	fmt.Printf("Terminé à %s\n", time.Now().Format("2006-01-02 15:04:05"))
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
		return 0, fmt.Errorf("unité inconnue: %v", unit)
	}
}

// Crée un répertoire basé sur le domaine du site web
func CreateOutputDirectory(url string) (string, error) {
	// Extraire le domaine
	domain := strings.TrimPrefix(strings.TrimPrefix(url, "https://"), "http://")
	domain = strings.Split(domain, "/")[0] // Garder uniquement le domaine principal

	// Créer le répertoire
	outputDir, err := ResolvePath(domain)
	if err != nil {
		return "", fmt.Errorf("erreur lors de la résolution du chemin : %v", err)
	}

	err = os.MkdirAll(outputDir, os.ModePerm)
	if err != nil {
		return "", fmt.Errorf("erreur lors de la création du répertoire : %v", err)
	}

	return outputDir, nil
}

// Fonction pour résoudre les URL relatives
// func resolveRelativeURL(baseURL, resourceURL string) string {
// 	// Vérifier si l'URL est absolue (commence par http:// ou https://)
// 	if strings.HasPrefix(resourceURL, "http://") || strings.HasPrefix(resourceURL, "https://") {
// 		return resourceURL
// 	}

// 	// Si l'URL est relative, la résoudre en utilisant l'URL de base
// 	base, err := url.Parse(baseURL)
// 	if err != nil {
// 		log.Fatalf("Erreur lors de la résolution de l'URL de base : %v", err)
// 	}

// 	relativeURL, err := base.Parse(resourceURL)
// 	if err != nil {
// 		log.Fatalf("Erreur lors de la résolution de l'URL relative : %v", err)
// 	}

// 	return relativeURL.String()
// }

func MirrorWebsite(urll string, rateLimit int64, rejectedExtensions, excludedPaths map[string]bool, convertLinks bool) error {
	// Créer le répertoire de sortie
	outputDir, err := CreateOutputDirectory(urll)
	if err != nil {
		return fmt.Errorf("erreur lors de la configuration du répertoire de sortie : %v", err)
	}

	// Télécharger la page principale
	htmlFile := filepath.Join(outputDir, "index.html")
	if err := DownloadFile(urll, htmlFile, rateLimit); err != nil {
		return fmt.Errorf("erreur lors du téléchargement de la page principale : %v", err)
	}

	// Analyser les ressources
	resources, err := ParseResources(htmlFile, rejectedExtensions, excludedPaths)
	if err != nil {
		return fmt.Errorf("erreur lors de l'analyse des ressources : %v", err)
	}

	// Résoudre l'URL de base
	baseURL, err := url.Parse(urll)
	if err != nil {
		return fmt.Errorf("URL de base invalide : %v", err)
	}

	// Télécharger les ressources en parallèle
	var wg sync.WaitGroup
	for _, resource := range resources {
		// Vérification de l'exclusion avant de télécharger
		if isExcluded(resource, excludedPaths) {
			log.Printf("Ressource exclue : %s\n", resource)
			continue // Passer à la ressource suivante sans la télécharger
		}

		wg.Add(1)
		go func(resource string) {
			defer wg.Done()

			// Résoudre les URLs relatives
			resourceURL, err := baseURL.Parse(resource)
			if err != nil {
				log.Printf("Lien invalide : %s\n", resource)
				return
			}

			// Créer le chemin de la ressource
			subDir := "others"
			ext := strings.ToLower(filepath.Ext(resource))
			if ext == ".css" {
				subDir = "css"
			} else if ext == ".jpg" || ext == ".png" || ext == ".gif" {
				subDir = "img"
			}
			resourcePath := filepath.Join(outputDir, subDir, filepath.Base(resource))
			os.MkdirAll(filepath.Dir(resourcePath), os.ModePerm)

			// Télécharger la ressource
			if err := DownloadFile(resourceURL.String(), resourcePath, rateLimit); err != nil {
				log.Printf("erreur lors du téléchargement de la ressource : %s\n", resource)
			}
		}(resource)
	}
	wg.Wait()

	// Convertir les liens
	if convertLinks {
		if err := ConvertLinks(htmlFile, outputDir); err != nil {
			return fmt.Errorf("erreur lors de la conversion des liens : %v", err)
		}
	}

	return nil
}

func isExcluded(resource string, excludedPaths map[string]bool) bool {
	// Si la ressource est un chemin absolu ou relatif
	for path := range excludedPaths {
		if strings.Contains(resource, path) {
			return true
		}
	}
	return false
}

// ParseResources analyse les ressources dans un fichier HTML.
func ParseResources(htmlFile string, rejectedExtensions, excludedPaths map[string]bool) ([]string, error) {
	file, err := os.Open(htmlFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	doc, err := html.Parse(file)
	if err != nil {
		return nil, fmt.Errorf("erreur lors de l'analyse du HTML : %v", err)
	}

	var resources []string
	var traverse func(*html.Node)
	traverse = func(node *html.Node) {
		if node.Type == html.ElementNode {
			var attrKey string
			switch node.Data {
			case "a", "link":
				attrKey = "href"
			case "img", "script":
				attrKey = "src"
			}

			if attrKey != "" {
				for _, attr := range node.Attr {
					if attr.Key == attrKey {
						resource := attr.Val
						if ext := filepath.Ext(resource); rejectedExtensions[ext] {
							continue
						}
						if excludedPaths[resource] {
							continue
						}
						resources = append(resources, resource)
					}
				}
			}
		}

		for child := node.FirstChild; child != nil; child = child.NextSibling {
			traverse(child)
		}
	}
	traverse(doc)

	return resources, nil
}

// ConvertLinks convertit les liens dans le fichier HTML pour une visualisation hors ligne.
func ConvertLinks(htmlFile, outputDir string) error {
	file, err := os.ReadFile(htmlFile)
	if err != nil {
		return fmt.Errorf("erreur lors de la lecture du fichier HTML : %v", err)
	}

	content := string(file)
	// Exemple de modification des liens relatifs
	content = strings.ReplaceAll(content, "http://", "offline://")

	newFilePath := filepath.Join(outputDir, "converted_index.html")
	if err := os.WriteFile(newFilePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("erreur lors de l'écriture du fichier converti : %v", err)
	}

	return nil
}

// // Fonction MirrorWebsite modifiée pour utiliser la résolution des URL
// func MirrorWebsite(url string, rateLimit int64, rejectedExtensions, excludedPaths map[string]bool, convertLinks bool) error {
// 	// Créer le répertoire de sortie
// 	outputDir, err := CreateOutputDirectory(url)
// 	if err != nil {
// 		return fmt.Errorf("Erreur lors de la configuration du répertoire de sortie : %v", err)
// 	}

// 	// Étape 1 : Télécharger la page principale
// 	htmlFile := filepath.Join(outputDir, "index.html")
// 	if err := DownloadFile(url, htmlFile, rateLimit); err != nil {
// 		return fmt.Errorf("Erreur lors du téléchargement de la page principale : %v", err)
// 	}

// 	// Étape 2 : Analyser les ressources (balises a, link, img)
// 	resources, err := ParseResources(htmlFile, rejectedExtensions, excludedPaths)
// 	if err != nil {
// 		return fmt.Errorf("Erreur lors de l'analyse des ressources : %v", err)
// 	}

// 	// Étape 3 : Télécharger les ressources associées
// 	for _, resource := range resources {
// 		// Résoudre les URLs relatives
// 		absoluteResourceURL := resolveRelativeURL(url, resource)

// 		resourcePath := filepath.Join(outputDir, filepath.Base(absoluteResourceURL))
// 		if err := DownloadFile(absoluteResourceURL, resourcePath, rateLimit); err != nil {
// 			log.Printf("Échec du téléchargement de la ressource : %s\n", absoluteResourceURL)
// 		}
// 	}

// 	// Étape 4 : Convertir les liens pour la visualisation hors ligne
// 	if convertLinks {
// 		if err := ConvertLinks(htmlFile, outputDir); err != nil {
// 			return fmt.Errorf("Erreur lors de la conversion des liens : %v", err)
// 		}
// 	}

// 	return nil
// }
