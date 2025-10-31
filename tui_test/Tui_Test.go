package main

import (
    "fmt"
    "log"
    "strings"
    "time"
    "unicode/utf8"

    "github.com/gdamore/tcell/v2"
)

const (
    typeDelayHeader  = 15 * time.Millisecond
    typeDelayItem    = 12 * time.Millisecond
    typeDelayContent = 10 * time.Millisecond
)

func main() {
    // Customize your topics here (exactly 5 as requested)
    topics := []string{
        "Dashboard",
        "Projects",
        "Settings",
        "Help & About",
        "Exit",
    }

    screen, err := tcell.NewScreen()
    if err != nil {
        log.Fatalf("creating screen: %v", err)
    }
    if err := screen.Init(); err != nil {
        log.Fatalf("initializing screen: %v", err)
    }
    defer screen.Fini()

    // Styles
    base := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorReset)
    heading := base.Bold(true).Foreground(tcell.ColorLightCyan)
    normal := base
    highlight := base.Background(tcell.ColorDarkSlateGray).Foreground(tcell.ColorWhite)
    help := base.Dim(true).Foreground(tcell.ColorSilver)

    // Initial animated render
    selected := 0
    renderMenu(screen, topics, selected, heading, normal, highlight, help, true)

    // Event loop
    for {
        ev := screen.PollEvent()
        switch e := ev.(type) {
        case *tcell.EventResize:
            screen.Clear()
            renderMenu(screen, topics, selected, heading, normal, highlight, help, false)

        case *tcell.EventKey:
            switch e.Key() {
            case tcell.KeyUp:
                selected = (selected - 1 + len(topics)) % len(topics)
                renderMenu(screen, topics, selected, heading, normal, highlight, help, false)
            case tcell.KeyDown:
                selected = (selected + 1) % len(topics)
                renderMenu(screen, topics, selected, heading, normal, highlight, help, false)
            case tcell.KeyEnter:
                title := topics[selected]
                if strings.EqualFold(title, "Exit") {
                    return
                }
                showDetails(screen, title, base, heading, help)
                // Repaint menu after returning
                renderMenu(screen, topics, selected, heading, normal, highlight, help, false)
            case tcell.KeyEscape:
                return
            case tcell.KeyCtrlC:
                return
            default:
                // Rune shortcuts
                switch e.Rune() {
                case 'q', 'Q':
                    return
                }
            }
        }
    }
}

// renderMenu draws the header, help text and the menu items.
// If animate is true, it typewrites the header and each menu item.
func renderMenu(
    s tcell.Screen,
    items []string,
    selected int,
    heading, normal, highlight, help tcell.Style,
    animate bool,
) {
    w, h := s.Size()
    s.Clear()

    title := "Select a Topic"
    sub := "Use ↑/↓ to navigate · Enter to select · Esc or q to quit"
    menuWidth := longestWidth(items) + 4 // padding for bullet + spacing
    startY := h/2 - len(items)/2
    startX := w/2 - menuWidth/2

    // Heading centered
    titleX := w/2 - runeWidth(title)/2
    titleY := startY - 4
    if titleY < 1 {
        titleY = 1
    }
    if animate {
        typewrite(s, titleX, titleY, title, heading, typeDelayHeader)
    } else {
        drawText(s, titleX, titleY, title, heading)
    }

    // Help text
    helpX := w/2 - runeWidth(sub)/2
    helpY := titleY + 2
    drawText(s, helpX, helpY, sub, help)

    // Menu items
    for i, it := range items {
        y := startY + i
        bullet := "• "
        line := bullet + it

        // Base draw area clear
        clearLine(s, startX, y, menuWidth)

        style := normal
        if i == selected {
            style = highlight
        }

        if animate {
            // Typewrite bullet + text
            typewrite(s, startX, y, bullet, style, typeDelayItem/2)
            typewrite(s, startX+runeWidth(bullet), y, it, style, typeDelayItem)
        } else {
            drawText(s, startX, y, line, style)
        }
    }
    s.Show()
}

// showDetails clears the screen and shows a simple details view with typewriter effect.
// Press any key to go back.
func showDetails(s tcell.Screen, topic string, base, heading, help tcell.Style) {
    w, h := s.Size()
    s.Clear()

    title := fmt.Sprintf("◈ %s", topic)
    body := []string{
        fmt.Sprintf("You selected “%s”.", topic),
        "",
        "This is a placeholder details view.",
        "Add your content, actions, or submenus here.",
    }
    hint := "Press any key to return to the menu"

    // Layout
    titleX := w/2 - runeWidth(title)/2
    titleY := h/2 - len(body)/2 - 2
    if titleY < 1 {
        titleY = 1
    }

    typewrite(s, titleX, titleY, title, heading, typeDelayHeader)

    y := titleY + 2
    for _, line := range body {
        x := w/2 - runeWidth(line)/2
        typewrite(s, x, y, line, base, typeDelayContent)
        y++
    }

    hintX := w/2 - runeWidth(hint)/2
    drawText(s, hintX, y+2, hint, help)
    s.Show()

    // Wait for any key
    for {
        ev := s.PollEvent()
        if _, ok := ev.(*tcell.EventKey); ok {
            break
        }
    }
}

// --------- helpers ----------

func typewrite(s tcell.Screen, x, y int, text string, style tcell.Style, delay time.Duration) {
    col := x
    for len(text) > 0 {
        r, size := utf8.DecodeRuneInString(text)
        text = text[size:]
        s.SetContent(col, y, r, nil, style)
        s.Show()
        time.Sleep(delay)
        col += runeCellWidth(r)
    }
}

func drawText(s tcell.Screen, x, y int, text string, style tcell.Style) {
    col := x
    for _, r := range text {
        s.SetContent(col, y, r, nil, style)
        col += runeCellWidth(r)
    }
}

func clearLine(s tcell.Screen, x, y, width int) {
    for i := 0; i < width; i++ {
        s.SetContent(x+i, y, ' ', nil, tcell.StyleDefault)
    }
}

func runeWidth(s string) int {
    w := 0
    for _, r := range s {
        w += runeCellWidth(r)
    }
    return w
}

func runeCellWidth(r rune) int {
    // Use a simple width of 1 for most runes; wide East Asian glyphs could be 2.
    // tcell provides rune width via runewidth package internally; this is enough for typical ASCII/UTF-8.
    if r == 0 {
        return 0
    }
    // Basic heuristic: treat combining marks as zero width
    if r >= 0x300 && r <= 0x36F {
        return 0
    }
    return 1
}

func longestWidth(items []string) int {
    max := 0
    for _, s := range items {
        w := runeWidth("• " + s)
        if w > max {
            max = w
        }
    }
    return max
}