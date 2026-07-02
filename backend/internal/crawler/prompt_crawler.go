package crawler

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"yulai-canvas/backend/internal/model"
	"yulai-canvas/backend/internal/repository"

	"github.com/rs/zerolog/log"
)

const bt = "\u0060" // backtick character

type categoryDef struct {
	Category string
	BaseURL  string
	Build    func(baseURL string) ([]rawPrompt, error)
}

type rawPrompt struct {
	SourceID string
	Title    string
	CoverURL string
	Prompt   string
	Tags     []string
	Preview  string
	Datetime string
}

type PromptCrawler struct {
	repo       *repository.PromptRepo
	categories []categoryDef
}

func NewPromptCrawler() *PromptCrawler {
	c := &PromptCrawler{repo: repository.NewPromptRepo()}

	c.categories = []categoryDef{
		{Category: "gpt-image-2-prompts",
			BaseURL: "https://raw.githubusercontent.com/mageia/awesome-gpt-image-2-API-and-Prompts/main",
			Build:   buildGptImage2Prompts},
		{Category: "awesome-gpt-image",
			BaseURL: "https://raw.githubusercontent.com/ZeroLu/awesome-gpt-image/main",
			Build:   buildAwesomeGptImagePrompts},
		{Category: "awesome-gpt4o-image-prompts",
			BaseURL: "https://raw.githubusercontent.com/ImgEdify/Awesome-GPT4o-Image-Prompts/main",
			Build:   buildAwesomeGpt4oImagePrompts},
		{Category: "youmind-gpt-image-2",
			BaseURL: "https://raw.githubusercontent.com/YouMind-OpenLab/awesome-gpt-image-2/main",
			Build:   buildYouMindPrompts},
		{Category: "youmind-nano-banana-pro",
			BaseURL: "https://raw.githubusercontent.com/YouMind-OpenLab/awesome-nano-banana-pro-prompts/main",
			Build:   buildYouMindPrompts},
		{Category: "davidwu-gpt-image2-prompts",
			BaseURL: "https://raw.githubusercontent.com/davidwuw0811-boop/awesome-gpt-image2-prompts/main",
			Build:   buildDavidWuGptImage2Prompts},
	}

	return c
}

func (c *PromptCrawler) Run() (int, error) {
	githubURLs := map[string]string{
		"gpt-image-2-prompts":        "https://github.com/mageia/awesome-gpt-image-2-API-and-Prompts",
		"awesome-gpt-image":          "https://github.com/ZeroLu/awesome-gpt-image",
		"awesome-gpt4o-image-prompts": "https://github.com/ImgEdify/Awesome-GPT4o-Image-Prompts",
		"youmind-gpt-image-2":        "https://github.com/YouMind-OpenLab/awesome-gpt-image-2",
		"youmind-nano-banana-pro":    "https://github.com/YouMind-OpenLab/awesome-nano-banana-pro-prompts",
		"davidwu-gpt-image2-prompts": "https://github.com/davidwuw0811-boop/awesome-gpt-image2-prompts",
	}

	var total int
	for _, cat := range c.categories {
		log.Info().Str("category", cat.Category).Msg("开始爬取")

		rawItems, err := cat.Build(cat.BaseURL)
		if err != nil {
			log.Error().Err(err).Str("category", cat.Category).Msg("爬取失败")
			continue
		}

		for _, item := range rawItems {
			now := time.Now()
			createdAt := now
			if item.Datetime != "" {
				if t, err := time.Parse(time.RFC3339, item.Datetime); err == nil {
					createdAt = t
				}
			}

			p := &model.Prompt{
				SourceID:  item.SourceID,
				Title:     item.Title,
				CoverURL:  item.CoverURL,
				Prompt:    item.Prompt,
				Tags:      item.Tags,
				Category:  cat.Category,
				GithubURL: githubURLs[cat.Category],
				Preview:   item.Preview,
				CreatedAt: createdAt,
				UpdatedAt: now,
			}

			if err := c.repo.Upsert(p); err != nil {
				log.Error().Err(err).Str("source_id", item.SourceID).Msg("入库失败")
				continue
			}
			total++
		}

		log.Info().Str("category", cat.Category).Int("count", len(rawItems)).Msg("爬取完成")
	}

	return total, nil
}

// --- HTTP helpers ---

func fetchText(baseURL, file string) (string, error) {
	url := fmt.Sprintf("%s/%s", baseURL, file)
	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("fetch %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetch %s: status %d", url, resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", url, err)
	}
	return string(body), nil
}

// --- Parsing helpers ---

func splitBeforeHeading(markdown, prefix string) []string {
	var blocks []string
	lines := strings.Split(markdown, "\n")
	var cur []string
	for _, line := range lines {
		if strings.HasPrefix(line, prefix) && len(cur) > 0 {
			blocks = append(blocks, strings.Join(cur, "\n"))
			cur = nil
		}
		cur = append(cur, line)
	}
	if len(cur) > 0 {
		blocks = append(blocks, strings.Join(cur, "\n"))
	}
	return blocks
}

func firstMatch(text, pattern string) string {
	re := regexp.MustCompile(pattern)
	m := re.FindStringSubmatch(text)
	if len(m) > 1 {
		return m[1]
	}
	return ""
}

func extractMarkdownImages(baseURL, markdown string) []string {
	re := regexp.MustCompile(`!\[[^\]]*\]\(([^)]+)\)`)
	matches := re.FindAllStringSubmatch(markdown, -1)
	var images []string
	for _, m := range matches {
		if img := absoluteImage(baseURL, m[1]); img != "" {
			images = append(images, img)
		}
	}
	return images
}

func absoluteImage(baseURL, image string) string {
	if image == "" {
		return ""
	}
	if strings.HasPrefix(image, "http://") || strings.HasPrefix(image, "https://") {
		return image
	}
	image = strings.TrimPrefix(image, "./")
	return fmt.Sprintf("%s/%s", baseURL, image)
}

func markdownPreview(images []string) string {
	var parts []string
	for _, img := range images {
		if img != "" {
			parts = append(parts, fmt.Sprintf("![](%s)", img))
		}
	}
	return strings.Join(parts, "\n\n")
}

func tagsFromCategory(category string) []string {
	re := regexp.MustCompile(`\s+Cases$`)
	c := re.ReplaceAllString(category, "")
	return splitTags(c, `\s*(?:&|and)\s*`)
}

func tagsFromHeading(heading string) []string {
	re := regexp.MustCompile(`[^\p{L}\p{N}/&、与 ]`)
	cleaned := re.ReplaceAllString(heading, "")
	return splitTags(cleaned, `\s*(?:/|&|、|与)\s*`)
}

func splitTags(value, pattern string) []string {
	re := regexp.MustCompile(pattern)
	parts := re.Split(value, -1)
	var result []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		p = strings.ToLower(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

func leftPad(n int) string {
	return fmt.Sprintf("%04d", n)
}

func intMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// --- Build: gpt-image-2-prompts ---

func buildGptImage2Prompts(baseURL string) ([]rawPrompt, error) {
	jsonStr, err := fetchText(baseURL, "data/ingested_tweets.json")
	if err != nil {
		return nil, err
	}

	records := extractTweetRecords(jsonStr)

	caseFiles := []string{"README.md", "cases/ad-creative.md", "cases/character.md",
		"cases/comparison.md", "cases/ecommerce.md", "cases/portrait.md", "cases/poster.md", "cases/ui.md"}
	cases := make(map[string]string)
	for _, file := range caseFiles {
		md, err := fetchText(baseURL, file)
		if err != nil {
			continue
		}
		collectGptImage2Cases(cases, md)
	}

	var items []rawPrompt
	for i, r := range records {
		prompt, ok := cases[r.TweetURL]
		if !ok || r.Title == "" || prompt == "" || r.ImageDir == "" {
			continue
		}
		img := fmt.Sprintf("%s/%s/output.jpg", baseURL, r.ImageDir)
		items = append(items, rawPrompt{
			SourceID: fmt.Sprintf("gpt-image-2-prompts-%s", leftPad(i+1)),
			Title:    r.Title,
			CoverURL: img,
			Prompt:   prompt,
			Tags:     tagsFromCategory(r.Category),
			Preview:  markdownPreview([]string{img}),
			Datetime: r.AddedAt,
		})
	}
	return items, nil
}

type tweetRecord struct {
	Title    string
	TweetURL string
	ImageDir string
	Category string
	AddedAt  string
}

func extractTweetRecords(jsonStr string) []tweetRecord {
	titles := extractJSONStringArray(jsonStr, "title")
	urls := extractJSONStringArray(jsonStr, "tweet_url")
	dirs := extractJSONStringArray(jsonStr, "image_dir")
	cats := extractJSONStringArray(jsonStr, "category")
	dates := extractJSONStringArray(jsonStr, "added_at")
	n := intMax(len(titles), intMax(len(urls), len(dirs)))
	var records []tweetRecord
	for i := 0; i < n; i++ {
		r := tweetRecord{}
		if i < len(titles) {
			r.Title = titles[i]
		}
		if i < len(urls) {
			r.TweetURL = urls[i]
		}
		if i < len(dirs) {
			r.ImageDir = dirs[i]
		}
		if i < len(cats) {
			r.Category = cats[i]
		}
		if i < len(dates) {
			r.AddedAt = dates[i]
		}
		records = append(records, r)
	}
	return records
}

func extractJSONStringArray(jsonStr, key string) []string {
	re := regexp.MustCompile(`"` + regexp.QuoteMeta(key) + `"\s*:\s*"([^"]*)"`)
	matches := re.FindAllStringSubmatch(jsonStr, -1)
	var result []string
	for _, m := range matches {
		result = append(result, m[1])
	}
	return result
}

func collectGptImage2Cases(cases map[string]string, markdown string) {
	pattern := fmt.Sprintf(`### Case \d+: \[[^\]]+\]\(([^)]+)\).*?\*\*Prompt:\*\*\s*\n\s*%s{3}[\w-]*\n(.*?)\n%s{3}`, bt, bt)
	re := regexp.MustCompile(pattern)
	matches := re.FindAllStringSubmatch(markdown, -1)
	for _, m := range matches {
		cases[m[1]] = strings.TrimSpace(m[2])
	}
}

// --- Build: awesome-gpt-image ---

func buildAwesomeGptImagePrompts(baseURL string) ([]rawPrompt, error) {
	md, err := fetchText(baseURL, "README.zh-CN.md")
	if err != nil {
		return nil, err
	}

	var items []rawPrompt
	for _, section := range splitBeforeHeading(md, "## ") {
		tags := tagsFromHeading(firstMatch(section, `^##\s+(.+)$`))
		for _, block := range splitBeforeHeading(section, "### ") {
			title := firstMatch(block, `^###\s+(.+)$`)
			titleRe := regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
			title = titleRe.ReplaceAllString(title, "$1")
			title = strings.TrimSpace(title)

			promptPattern := fmt.Sprintf(`\*\*提示词:\*\*\s*\n\s*%s{3}[\w-]*\n(.*?)\n%s{3}`, bt, bt)
			prompt := firstMatch(block, promptPattern)
			prompt = strings.TrimSpace(prompt)

			if title == "" || prompt == "" {
				continue
			}
			images := extractMarkdownImages(baseURL, block)
			cover := ""
			if len(images) > 0 {
				cover = images[0]
			}
			items = append(items, rawPrompt{
				SourceID: fmt.Sprintf("awesome-gpt-image-%s", leftPad(len(items)+1)),
				Title:    title,
				CoverURL: cover,
				Prompt:   prompt,
				Tags:     tags,
				Preview:  markdownPreview(images),
			})
		}
	}
	return items, nil
}

// --- Build: awesome-gpt4o-image-prompts ---

func buildAwesomeGpt4oImagePrompts(baseURL string) ([]rawPrompt, error) {
	md, err := fetchText(baseURL, "README.zh-CN.md")
	if err != nil {
		return nil, err
	}

	var items []rawPrompt
	for _, block := range splitBeforeHeading(md, "### ") {
		title := strings.TrimSpace(firstMatch(block, `^###\s+(.+)$`))
		promptPattern := fmt.Sprintf(`- \*\*提示词文本：\*\*\s*%s(.*?)%s`, bt, bt)
		prompt := strings.TrimSpace(firstMatch(block, promptPattern))
		if title == "" || prompt == "" {
			continue
		}
		images := extractMarkdownImages(baseURL, block)
		cover := ""
		if len(images) > 0 {
			cover = images[0]
		}
		items = append(items, rawPrompt{
			SourceID: fmt.Sprintf("awesome-gpt4o-image-prompts-%s", leftPad(len(items)+1)),
			Title:    title,
			CoverURL: cover,
			Prompt:   prompt,
			Tags:     []string{"gpt4o"},
			Preview:  markdownPreview(images),
		})
	}
	return items, nil
}

// --- Build: youmind ---

func buildYouMindPrompts(baseURL string) ([]rawPrompt, error) {
	md, err := fetchText(baseURL, "README_zh.md")
	if err != nil {
		md2, err2 := fetchText(baseURL, "README.zh-CN.md")
		if err2 != nil {
			return nil, fmt.Errorf("both README_zh.md and README.zh-CN.md failed: %w / %v", err, err2)
		}
		md = md2
	}

	var items []rawPrompt
	for _, block := range splitBeforeHeading(md, "### ") {
		title := strings.TrimSpace(firstMatch(block, `^###\s+No\.\s*\d+:\s*(.+)$`))
		promptPattern := fmt.Sprintf(`#### .*?提示词\s*\n\s*%s{3}[\w-]*\n(.*?)\n%s{3}`, bt, bt)
		prompt := strings.TrimSpace(firstMatch(block, promptPattern))
		if title == "" || prompt == "" {
			continue
		}
		images := extractMarkdownImages(baseURL, block)
		cover := ""
		if len(images) > 0 {
			cover = images[0]
		}

		modelTag := inferModelTag(baseURL)
		ymTags := []string{modelTag}
		if prefix, ok := extractYouMindPrefix(title); ok {
			ymTags = append(ymTags, tagsFromHeading(prefix)...)
		}

		idPrefix := inferIDPrefix(baseURL)
		items = append(items, rawPrompt{
			SourceID: fmt.Sprintf("%s-%s", idPrefix, leftPad(len(items)+1)),
			Title:    title,
			CoverURL: cover,
			Prompt:   prompt,
			Tags:     ymTags,
			Preview:  markdownPreview(images),
		})
	}
	return items, nil
}

func inferModelTag(baseURL string) string {
	if strings.Contains(baseURL, "nano-banana-pro") {
		return "nano-banana-pro"
	}
	return "gpt-image-2"
}

func inferIDPrefix(baseURL string) string {
	if strings.Contains(baseURL, "nano-banana-pro") {
		return "youmind-nano-banana-pro"
	}
	return "youmind-gpt-image-2"
}

func extractYouMindPrefix(title string) (string, bool) {
	re := regexp.MustCompile(`^(.+?) - `)
	m := re.FindStringSubmatch(title)
	if len(m) > 1 {
		return m[1], true
	}
	return "", false
}

// --- Build: davidwu-gpt-image2-prompts ---

func buildDavidWuGptImage2Prompts(baseURL string) ([]rawPrompt, error) {
	jsonStr, err := fetchText(baseURL, "prompts.json")
	if err != nil {
		return nil, err
	}

	rawRecords := extractDWRecords(jsonStr)
	var items []rawPrompt
	for _, r := range rawRecords {
		title := strings.TrimSpace(r.TitleCn)
		if title == "" {
			title = strings.TrimSpace(r.TitleEn)
		}
		prompt := strings.TrimSpace(r.Prompt)
		if title == "" || prompt == "" {
			continue
		}
		img := absoluteImage(baseURL, r.Image)
		previewParts := []string{r.TitleEn, r.Note}
		if img != "" {
			previewParts = append(previewParts, fmt.Sprintf("![](%s)", img))
		}
		preview := strings.Join(previewParts, "\n\n")

		var tags []string
		for _, t := range []string{r.CategoryCn, r.Category, r.Author, r.Source} {
			if t != "" {
				tags = append(tags, strings.ToLower(strings.TrimSpace(t)))
			}
		}
		if r.NeedsRef {
			tags = append(tags, "需要参考图")
		}

		id := r.ID
		if id == 0 {
			id = len(items) + 1
		}
		items = append(items, rawPrompt{
			SourceID: fmt.Sprintf("davidwu-gpt-image2-prompts-%s", leftPad(id)),
			Title:    title,
			CoverURL: img,
			Prompt:   prompt,
			Tags:     tags,
			Preview:  preview,
		})
	}
	return items, nil
}

type dwRaw struct {
	ID         int
	TitleEn    string
	TitleCn    string
	Category   string
	CategoryCn string
	Prompt     string
	Note       string
	Author     string
	Source     string
	NeedsRef   bool
	Image      string
}

func extractDWRecords(jsonStr string) []dwRaw {
	objectPattern := regexp.MustCompile(`\{[^{}]*\}`)
	objects := objectPattern.FindAllString(jsonStr, -1)

	var records []dwRaw
	for _, obj := range objects {
		r := dwRaw{
			TitleEn:    getStringField(obj, "title_en"),
			TitleCn:    getStringField(obj, "title_cn"),
			Category:   getStringField(obj, "category"),
			CategoryCn: getStringField(obj, "category_cn"),
			Prompt:     getStringField(obj, "prompt"),
			Note:       getStringField(obj, "note"),
			Author:     getStringField(obj, "author"),
			Source:     getStringField(obj, "source"),
			Image:      getStringField(obj, "image"),
			ID:         getIntField(obj, "id"),
			NeedsRef:   getBoolField(obj, "needs_ref"),
		}
		records = append(records, r)
	}
	return records
}

func getStringField(obj, key string) string {
	re := regexp.MustCompile(`"` + regexp.QuoteMeta(key) + `"\s*:\s*"([^"]*)"`)
	m := re.FindStringSubmatch(obj)
	if len(m) > 1 {
		return m[1]
	}
	return ""
}

func getIntField(obj, key string) int {
	re := regexp.MustCompile(`"` + regexp.QuoteMeta(key) + `"\s*:\s*(\d+)`)
	m := re.FindStringSubmatch(obj)
	if len(m) > 1 {
		var n int
		fmt.Sscanf(m[1], "%d", &n)
		return n
	}
	return 0
}

func getBoolField(obj, key string) bool {
	re := regexp.MustCompile(`"` + regexp.QuoteMeta(key) + `"\s*:\s*(true|false)`)
	m := re.FindStringSubmatch(obj)
	if len(m) > 1 {
		return m[1] == "true"
	}
	return false
}
