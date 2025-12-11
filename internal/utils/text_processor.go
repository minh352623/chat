package utils

import (
	"math"
	"sort"
	"strings"
	"unicode"
)

const (
	CosineSimilarityThreshold = 0.3
	NGramSize                 = 2
)

type TextProcessor struct{}

func NewTextProcessor() *TextProcessor {
	return &TextProcessor{}
}

func (tp *TextProcessor) Tokenize(text string) []string {
	text = strings.ToLower(text)
	var tokens []string

	var current strings.Builder
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			current.WriteRune(r)
		} else {
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
		}
	}
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}

	return tokens
}

func (tp *TextProcessor) GenerateNGrams(tokens []string, n int) []string {
	if len(tokens) < n {
		return tokens
	}

	var ngrams []string
	for i := 0; i <= len(tokens)-n; i++ {
		ngram := strings.Join(tokens[i:i+n], "")
		ngrams = append(ngrams, ngram)
	}
	return ngrams
}

func (tp *TextProcessor) SimpleStem(word string) string {
	word = strings.ToLower(word)

	if strings.HasSuffix(word, "ies") && len(word) > 3 {
		return word[:len(word)-3] + "i"
	}
	if strings.HasSuffix(word, "es") && len(word) > 2 {
		return word[:len(word)-2]
	}
	if strings.HasSuffix(word, "s") && len(word) > 1 {
		if !strings.HasSuffix(word, "ss") && !strings.HasSuffix(word, "us") {
			return word[:len(word)-1]
		}
	}
	if strings.HasSuffix(word, "ed") && len(word) > 2 {
		return word[:len(word)-2]
	}
	if strings.HasSuffix(word, "ing") && len(word) > 3 {
		return word[:len(word)-3]
	}

	return word
}

func (tp *TextProcessor) ComputeTokenFrequency(tokens []string) map[string]int {
	freq := make(map[string]int)
	for _, token := range tokens {
		freq[token]++
	}
	return freq
}

func (tp *TextProcessor) CosineSimilarity(vec1, vec2 map[string]int) float64 {
	if len(vec1) == 0 || len(vec2) == 0 {
		return 0.0
	}

	dotProduct := 0.0
	for key, val1 := range vec1 {
		if val2, exists := vec2[key]; exists {
			dotProduct += float64(val1 * val2)
		}
	}

	magnitude1 := 0.0
	for _, val := range vec1 {
		magnitude1 += float64(val * val)
	}
	magnitude1 = math.Sqrt(magnitude1)

	magnitude2 := 0.0
	for _, val := range vec2 {
		magnitude2 += float64(val * val)
	}
	magnitude2 = math.Sqrt(magnitude2)

	if magnitude1 == 0.0 || magnitude2 == 0.0 {
		return 0.0
	}

	return dotProduct / (magnitude1 * magnitude2)
}

func (tp *TextProcessor) VectorCosineSimilarity(vec1, vec2 []float64) float64 {
	if len(vec1) != len(vec2) || len(vec1) == 0 {
		return 0.0
	}

	dotProduct := 0.0
	magnitude1 := 0.0
	magnitude2 := 0.0

	for i := range vec1 {
		dotProduct += vec1[i] * vec2[i]
		magnitude1 += vec1[i] * vec1[i]
		magnitude2 += vec2[i] * vec2[i]
	}

	magnitude1 = math.Sqrt(magnitude1)
	magnitude2 = math.Sqrt(magnitude2)

	if magnitude1 == 0.0 || magnitude2 == 0.0 {
		return 0.0
	}

	return dotProduct / (magnitude1 * magnitude2)
}

func (tp *TextProcessor) JaccardSimilarity(set1, set2 []string) float64 {
	if len(set1) == 0 && len(set2) == 0 {
		return 1.0
	}
	if len(set1) == 0 || len(set2) == 0 {
		return 0.0
	}

	m1 := make(map[string]bool)
	for _, s := range set1 {
		m1[s] = true
	}

	m2 := make(map[string]bool)
	for _, s := range set2 {
		m2[s] = true
	}

	intersection := 0
	for s := range m1 {
		if m2[s] {
			intersection++
		}
	}

	union := len(m1) + len(m2) - intersection

	return float64(intersection) / float64(union)
}

func (tp *TextProcessor) LevenshteinDistance(s1, s2 string) int {
	if len(s1) == 0 {
		return len(s2)
	}
	if len(s2) == 0 {
		return len(s1)
	}

	d := make([][]int, len(s1)+1)
	for i := range d {
		d[i] = make([]int, len(s2)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}

	for i := 1; i <= len(s1); i++ {
		for j := 1; j <= len(s2); j++ {
			cost := 0
			if s1[i-1] != s2[j-1] {
				cost = 1
			}
			d[i][j] = min(
				d[i-1][j]+1,
				d[i][j-1]+1,
				d[i-1][j-1]+cost,
			)
		}
	}

	return d[len(s1)][len(s2)]
}

func (tp *TextProcessor) NormalizedLevenshteinSimilarity(s1, s2 string) float64 {
	maxLen := len(s1)
	if len(s2) > maxLen {
		maxLen = len(s2)
	}

	if maxLen == 0 {
		return 1.0
	}

	dist := tp.LevenshteinDistance(s1, s2)
	return 1.0 - float64(dist)/float64(maxLen)
}

func min(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}

// KeywordScore represents a keyword with its associated score
type KeywordScore struct {
	Keyword string
	Score   float64
}

func (tp *TextProcessor) SortKeywordsByScore(keywords map[string]float64) []KeywordScore {
	var sorted []KeywordScore
	for k, v := range keywords {
		sorted = append(sorted, KeywordScore{Keyword: k, Score: v})
	}

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Score > sorted[j].Score
	})

	return sorted
}

func (tp *TextProcessor) ComputeTFIDF(docTokens []string, allDocs [][]string) map[string]float64 {
	docFreq := make(map[string]int)
	for _, token := range docTokens {
		docFreq[token]++
	}

	inverseDocFreq := make(map[string]float64)
	for token := range docFreq {
		docCount := 0
		for _, doc := range allDocs {
			found := false
			for _, t := range doc {
				if t == token {
					found = true
					break
				}
			}
			if found {
				docCount++
			}
		}
		if docCount > 0 {
			inverseDocFreq[token] = math.Log(float64(len(allDocs)) / float64(docCount))
		}
	}

	tfidf := make(map[string]float64)
	for token, freq := range docFreq {
		tfidf[token] = float64(freq) * inverseDocFreq[token]
	}

	return tfidf
}
