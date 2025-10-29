package game

import (
	"math/rand"
	"strings"
	"time"
)

// TextProvider manages typing texts
type TextProvider struct {
	Texts     []string `json:"texts"`
	UsedTexts []string `json:"used_texts"`
	rand      *rand.Rand
}

// NewTextProvider creates a new text provider
func NewTextProvider() *TextProvider {
	return &TextProvider{
		Texts:     getDefaultTexts(),
		UsedTexts: make([]string, 0),
		rand:      rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// NewTextProviderWithTexts creates a new text provider with custom texts
func NewTextProviderWithTexts(texts []string) *TextProvider {
	return &TextProvider{
		Texts:     texts,
		UsedTexts: make([]string, 0),
		rand:      rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// GetRandomText returns a random text that hasn't been used recently
func (tp *TextProvider) GetRandomText() string {
	if len(tp.Texts) == 0 {
		return ""
	}

	// If we've used all texts, reset the used list
	if len(tp.UsedTexts) >= len(tp.Texts) {
		tp.UsedTexts = make([]string, 0)
	}

	// Get texts that haven't been used
	availableTexts := make([]string, 0)
	for _, text := range tp.Texts {
		if !tp.isTextUsed(text) {
			availableTexts = append(availableTexts, text)
		}
	}

	// If all texts have been used, pick from all texts
	if len(availableTexts) == 0 {
		availableTexts = tp.Texts
	}

	// Select random text
	selectedText := availableTexts[tp.rand.Intn(len(availableTexts))]
	tp.UsedTexts = append(tp.UsedTexts, selectedText)

	return selectedText
}

// GetTextByIndex returns a text by its index
func (tp *TextProvider) GetTextByIndex(index int) (string, bool) {
	if index >= 0 && index < len(tp.Texts) {
		return tp.Texts[index], true
	}
	return "", false
}

// AddText adds a new text to the provider
func (tp *TextProvider) AddText(text string) {
	tp.Texts = append(tp.Texts, text)
}

// RemoveText removes a text from the provider
func (tp *TextProvider) RemoveText(index int) bool {
	if index >= 0 && index < len(tp.Texts) {
		tp.Texts = append(tp.Texts[:index], tp.Texts[index+1:]...)
		return true
	}
	return false
}

// GetTextCount returns the number of available texts
func (tp *TextProvider) GetTextCount() int {
	return len(tp.Texts)
}

// ResetUsedTexts clears the list of used texts
func (tp *TextProvider) ResetUsedTexts() {
	tp.UsedTexts = make([]string, 0)
}

// ShuffleTexts shuffles the order of texts
func (tp *TextProvider) ShuffleTexts() {
	tp.rand.Shuffle(len(tp.Texts), func(i, j int) {
		tp.Texts[i], tp.Texts[j] = tp.Texts[j], tp.Texts[i]
	})
}

// isTextUsed checks if a text has been used recently
func (tp *TextProvider) isTextUsed(text string) bool {
	for _, usedText := range tp.UsedTexts {
		if usedText == text {
			return true
		}
	}
	return false
}

// getDefaultTexts returns the default set of typing texts
func getDefaultTexts() []string {
	return []string{
		"The quick brown fox jumps over the lazy dog. This pangram sentence contains every letter of the alphabet at least once.",
		"Technology has revolutionized the way we communicate, work, and live our daily lives in the modern world.",
		"Learning to type quickly and accurately is a valuable skill that can improve your productivity significantly.",
		"In the depths of winter, I finally learned that there was in me an invincible summer.",
		"The only way to do great work is to love what you do. If you haven't found it yet, keep looking.",
		"Success is not final, failure is not fatal: it is the courage to continue that counts.",
		"The future belongs to those who believe in the beauty of their dreams and work hard to achieve them.",
		"Programming is the art of telling another human what one wants the computer to do.",
		"The best time to plant a tree was 20 years ago. The second best time is now.",
		"Innovation distinguishes between a leader and a follower in any field of endeavor.",
	}
}

// TextDifficulty represents the difficulty level of a text
type TextDifficulty int

const (
	EasyDifficulty TextDifficulty = iota
	MediumDifficulty
	HardDifficulty
)

// String returns the string representation of the difficulty
func (d TextDifficulty) String() string {
	switch d {
	case EasyDifficulty:
		return "easy"
	case MediumDifficulty:
		return "medium"
	case HardDifficulty:
		return "hard"
	default:
		return "unknown"
	}
}

// TextInfo contains metadata about a text
type TextInfo struct {
	Text       string         `json:"text"`
	Difficulty TextDifficulty `json:"difficulty"`
	WordCount  int            `json:"word_count"`
	CharCount  int            `json:"char_count"`
	Category   string         `json:"category"`
}

// GetTextInfo returns detailed information about a text
func GetTextInfo(text string) TextInfo {
	words := strings.Fields(text)
	chars := len(text)

	// Simple difficulty calculation based on average word length
	avgWordLength := float64(chars) / float64(len(words))
	var difficulty TextDifficulty
	if avgWordLength < 4 {
		difficulty = EasyDifficulty
	} else if avgWordLength < 6 {
		difficulty = MediumDifficulty
	} else {
		difficulty = HardDifficulty
	}

	return TextInfo{
		Text:       text,
		Difficulty: difficulty,
		WordCount:  len(words),
		CharCount:  chars,
		Category:   "general",
	}
}

// GetTextsByDifficulty returns texts filtered by difficulty level
func (tp *TextProvider) GetTextsByDifficulty(difficulty TextDifficulty) []string {
	var filteredTexts []string
	for _, text := range tp.Texts {
		info := GetTextInfo(text)
		if info.Difficulty == difficulty {
			filteredTexts = append(filteredTexts, text)
		}
	}
	return filteredTexts
}

// GetRandomTextByDifficulty returns a random text of the specified difficulty
func (tp *TextProvider) GetRandomTextByDifficulty(difficulty TextDifficulty) string {
	texts := tp.GetTextsByDifficulty(difficulty)
	if len(texts) == 0 {
		return tp.GetRandomText() // Fallback to any text
	}

	return texts[tp.rand.Intn(len(texts))]
}