package ai

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/Hatsume0202/terminal-art-gallery/internal/ascii"
)

// LocalGenerator generates simple ASCII art using templates and random combinations.
// This is a fallback when no AI API key is available.
type LocalGenerator struct {
	rng *rand.Rand
}

// NewLocalGenerator creates a new local template-based generator.
func NewLocalGenerator() *LocalGenerator {
	return &LocalGenerator{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Name returns the generator name.
func (g *LocalGenerator) Name() string {
	return "Local Template Generator"
}

// Generate creates ASCII art using local templates.
func (g *LocalGenerator) Generate(prompt, styleID string) (*ascii.Artwork, error) {
	style, err := FindStyle(styleID)
	if err != nil {
		return nil, err
	}

	// Detect what the user wants and use appropriate template
	content := g.generateByCategory(prompt, style)

	id := fmt.Sprintf("local-%d", time.Now().UnixNano())
	title := fmt.Sprintf("Local: %s", prompt)

	art := ascii.NewArtwork(
		id,
		title,
		"Local Generator",
		"ai-generated",
		content,
		[]string{"ai-generated", styleID, "local"},
		fmt.Sprintf("Locally generated ASCII art of '%s' in %s style", prompt, style.Name),
	)
	art.Source = "ai-generated"

	return art, nil
}

// generateByCategory selects a template based on the prompt keywords.
func (g *LocalGenerator) generateByCategory(prompt string, style Style) string {
	lower := strings.ToLower(prompt)

	switch {
	case containsAny(lower, "cat", "kitten", "neko"):
		return g.generateCat(style)
	case containsAny(lower, "dog", "puppy"):
		return g.generateDog(style)
	case containsAny(lower, "tree", "forest", "plant"):
		return g.generateTree(style)
	case containsAny(lower, "heart", "love"):
		return g.generateHeart(style)
	case containsAny(lower, "star", "stars"):
		return g.generateStar(style)
	case containsAny(lower, "face", "smile", "happy"):
		return g.generateSmiley(style)
	case containsAny(lower, "house", "home", "building"):
		return g.generateHouse(style)
	case containsAny(lower, "mountain", "hill"):
		return g.generateMountain(style)
	case containsAny(lower, "flower", "rose", "bloom"):
		return g.generateFlower(style)
	case containsAny(lower, "fish", "whale", "dolphin"):
		return g.generateFish(style)
	default:
		return g.generateAbstract(prompt, style)
	}
}

// Template generators for various subjects.

func (g *LocalGenerator) generateCat(style Style) string {
	return `  /\_/\
 ( o.o )
  > ^ <
  /     \
 /       \
|  |   |  |
|  |   |  |
|  |___|  |
|         |
 \_______/
  meow!`
}

func (g *LocalGenerator) generateDog(style Style) string {
	return `    / \__
   (    @\___
   /         O
  /   (_____/
 /_____/   U
 |     |
 |     |
 |_____|
  woof!`
}

func (g *LocalGenerator) generateTree(style Style) string {
	return `      /\
     /  \
    /    \
   /______\
     /||\
    / || \
   /  ||  \
  /   ||   \
 /    ||    \
/_____||_____\
     ||||
     ||||
   ~~~~~~~~
   ~ tree ~
   ~~~~~~~~`
}

func (g *LocalGenerator) generateHeart(style Style) string {
	return `   *****     *****
  *******   *******
 ********* *********
 *******************
  *****************
   ***************
    *************
     ***********
      *********
       *******
        *****
         ***
          *`
}

func (g *LocalGenerator) generateStar(style Style) string {
	return `        *
       / \
      /   \
     /     \
    /       \
   *----*----*
    \       /
     \     /
      \   /
       \ /
        *
       / \
      /   \
     /     \
    /       \
   *---------*`
}

func (g *LocalGenerator) generateSmiley(style Style) string {
	return `   ***********
  ***************
 ***************
 ***   ***   ***
 ***    *    ***
 ***         ***
 ***  \___/  ***
 ***         ***
  ***************
   ***********`
}

func (g *LocalGenerator) generateHouse(style Style) string {
	return `      /\
     /  \
    /    \
   /______\
   |      |
   |  __  |
   | |  | |
   | |__| |
   |______|
    |    |
    |    |
  ~~~~~~~~~~
  ~  home  ~
  ~~~~~~~~~~`
}

func (g *LocalGenerator) generateMountain(style Style) string {
	return `         /\
        /  \
       /    \
      /      \
     /   /\   \
    /   /  \   \
   /   /    \   \
  /   /______\   \
 /              \
/________________\
    |        |
    |  peaks  |
    |________|`
}

func (g *LocalGenerator) generateFlower(style Style) string {
	return `     @   @
      @ @
   @@@@@@@@@@@
     @ @ @
      @@@
       @
       |
     @ | @
      \|/
       |
      / \
     |   |
   ~~|   |~~
   ~ flower ~
   ~~~~~~~~~~`
}

func (g *LocalGenerator) generateFish(style Style) string {
	return `        /\
       /  \
      / /\ \
     / /  \ \
    / /    \ \
   / /______\ \
  /____________\
  \____________/
   |  o    o  |
   |    __    |
   \___/  \___/
     \______/
    ~ fishy ~`
}

func (g *LocalGenerator) generateAbstract(prompt string, style Style) string {
	// Generate a random abstract pattern
	shapes := []string{"◇", "◆", "○", "●", "△", "▲", "□", "■", "☆", "★"}
	lines := make([]string, 15)

	for i := 0; i < 15; i++ {
		var line strings.Builder
		width := 20 + g.rng.Intn(20)
		for j := 0; j < width; j++ {
			if g.rng.Float64() < 0.3 {
				line.WriteString(shapes[g.rng.Intn(len(shapes))])
			} else {
				line.WriteRune(rune(' ' + g.rng.Intn(1)))
			}
		}
		lines[i] = line.String()
	}

	return fmt.Sprintf("/* Abstract: %s */\n%s", prompt, strings.Join(lines, "\n"))
}

// Helper function
func containsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
