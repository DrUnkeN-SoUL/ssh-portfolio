// Package main implements a rich, interactive SSH-based terminal portfolio.
// It showcases career history, projects, and skills using Bubble Tea and Lip Gloss over SSH.
package main

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/log"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/activeterm"
	bm "github.com/charmbracelet/wish/bubbletea"
	lm "github.com/charmbracelet/wish/logging"
	"github.com/muesli/termenv"
	qrcode "github.com/skip2/go-qrcode"
)

const (
	defaultPort      = "2222"
	matrixDuration   = 35 // frames before switching to boot
	bootTickInterval = 300 * time.Millisecond
	logoTickInterval = 12 * time.Millisecond
	tickInterval     = 100 * time.Millisecond
	gracefulShutdown = 5 * time.Second

	// synthwave draw constants
	gridZScale    = 8.0
	gridLineThick = 0.12
	vertLineSlope = 0.25
	vertLineTol   = 0.02
	dialogWidth   = 20
	dialogHeight  = 3

)

// ───────────────────────────────────────────────────────────────── palette ────

var (
	cPurple  = lipgloss.Color("#bd93f9")
	cCyan    = lipgloss.Color("#8be9fd")
	cGreen   = lipgloss.Color("#50fa7b")
	cYellow  = lipgloss.Color("#f1fa8c")
	cOrange  = lipgloss.Color("#ffb86c")
	cPink    = lipgloss.Color("#ff79c6")
	cDim     = lipgloss.Color("#4b5563")
	cDim2    = lipgloss.Color("#6b7280")
	cWhite   = lipgloss.Color("#f8f8f2")
	cRed     = lipgloss.Color("#ff5555")
	cBg      = lipgloss.Color("#0d0f14")
	cBgPanel = lipgloss.Color("#13151f")
	cAccent  = lipgloss.Color("#6272a4")
	cGold    = lipgloss.Color("#ffd700")

	sPurple = lipgloss.NewStyle().Foreground(cPurple).Bold(true)
	sCyan   = lipgloss.NewStyle().Foreground(cCyan)
	sGreen  = lipgloss.NewStyle().Foreground(cGreen)
	sYellow = lipgloss.NewStyle().Foreground(cYellow)
	sOrange = lipgloss.NewStyle().Foreground(cOrange)
	sPink   = lipgloss.NewStyle().Foreground(cPink)
	sDim    = lipgloss.NewStyle().Foreground(cDim)
	sDim2   = lipgloss.NewStyle().Foreground(cDim2)
	sWhite  = lipgloss.NewStyle().Foreground(cWhite)
	sRed    = lipgloss.NewStyle().Foreground(cRed)
	sGold   = lipgloss.NewStyle().Foreground(cGold).Bold(true)

	sTag = lipgloss.NewStyle().
		Foreground(cCyan).
		Padding(0, 1)

	sTagPurple = sTag.Foreground(cPurple)
	sTagGreen  = sTag.Foreground(cGreen)
	sTagYellow = sTag.Foreground(cYellow)
	sTagOrange = sTag.Foreground(cOrange)
	sTagPink   = sTag.Foreground(cPink)
	sTagCyan   = sTag.Foreground(cCyan)

	// Pre-built styles used in the hot draw path — avoids per-cell allocations.
	styleCyan  = lipgloss.NewStyle().Foreground(cCyan).Bold(true)
	styleGreen = lipgloss.NewStyle().Foreground(cGreen).Bold(true)
	styleWhite = lipgloss.NewStyle().Foreground(cWhite)
	styleDim   = lipgloss.NewStyle().Foreground(cDim)
	stylePink  = lipgloss.NewStyle().Foreground(cPink).Bold(true)
)

// ─────────────────────────────────────────────────────────────── ascii art ────

const logo = `
███╗   ███╗ █████╗ ████████╗██╗  ██╗███████╗██╗    ██╗███████╗
████╗ ████║██╔══██╗╚══██╔══╝██║  ██║██╔════╝██║    ██║██╔════╝
██╔████╔██║███████║   ██║   ███████║█████╗  ██║ █╗ ██║███████╗
██║╚██╔╝██║██╔══██║   ██║   ██╔══██║██╔══╝  ██║███╗██║╚════██║
██║ ╚═╝ ██║██║  ██║   ██║   ██║  ██║███████╗╚███╔███╔╝███████║
╚═╝     ╚═╝╚═╝  ╚═╝   ╚═╝   ╚═╝  ╚═╝╚══════╝ ╚══╝╚══╝ ╚══════╝`

// Gradient colours applied per-line of the logo.
var logoGradient = []lipgloss.Color{
	"#ff79c6", // pink
	"#bd93f9", // purple
	"#8be9fd", // cyan
	"#50fa7b", // green
	"#f1fa8c", // yellow
	"#ffb86c", // orange
	"#ff79c6", // back to pink
}

// ──────────────────────────────────────────────────────────────── boot seq ────

type bootLine struct {
	tag string
	msg string
	col lipgloss.Color
}

var bootSequence = []bootLine{
	{"SYS", "Initializing secure enclave  ·  chacha20-poly1305 negotiated", cGreen},
	{"NET", "Establishing encrypted tunnel ···  RTT 12ms  latency OK", cCyan},
	{"MEM", "Allocating portfolio heap  ·  1024 MB RAM  ·  10 GB NVMe  ✓", cPurple},
	{"CLI", "ssh portfolio v1.1.0  ·  go1.23  ·  charmbracelet/wish  ·  TrueColor", cGreen},
	{"AWS", "eu-central-1 HealthCheck  →  FastAPI /health  HTTP 200  ✓", cOrange},
	{"GCP", "BigQuery billing export validated  ·  dataset: cost_export  ✓", cYellow},
	{"AZR", "Azure AD multi-tenant token refreshed  ·  exp: +3600s  ✓", cCyan},
	{"DB ", "PostgreSQL  4/10 conns  ·  Redis PONG  ·  Migrations: up  ✓", cGreen},
	{"K8S", "Pods: portfolio-7d9f4b Running  ·  Readiness probe: ✓", cPurple},
	{"AI ", "Bedrock Nova Lite loaded  ·  tool-use enabled  ·  ctx: 200k", cPink},
	{"OK ", "Profile compiled successfully  ·  Launching TUI  ···", cGreen},
}

// ───────────────────────────────────────────────────────────── data / copy ────

type experience struct {
	role, company, period, note string
	bullets                     []string
	stack                       []string
	tagStyle                    func(string) string
}

type project struct {
	icon, name, org, desc, stack string
}

var experiences = []experience{
	{
		role: "Backend Engineer", company: "CloudPositive  ☁  Pre-Launch Startup",
		period: "Nov 2023 – Present", note: "Remote · Full-time",
		bullets: []string{
			"Architected a tenant-segregated, event-driven FastAPI backend using SQLAlchemy and Alembic",
			"Designed and maintained AWS ECS services, EC2 instance auto-scaling, RDS databases, and EventBridge cron actions",
			"Engineered credential-less AWS onboarding using dynamic CloudFormation templates, IAM AssumeRole trust relationships, and SQS-triggered ingestion pipelines",
			"Deployed ingestion engines using Amazon S3, AWS Glue, and Amazon Athena to analyze CUR (Cost & Usage Reports) data",
			"Built AWS account cost validation microservices running on AWS Lambda as ASGI serverless API servers",
			"Built credential-less GCP integration querying BigQuery billing exports directly using GCP IAM service accounts and Compute Engines",
			"Built credential-less Azure onboarding generating dynamic ARM templates with Entra ID tenant app service principals to extract data via Pandas and PyArrow",
			"Maintained AWS pre-deployment cost prediction integrations in GitHub using LangChain and custom AI checks",
			"Managed server infrastructure (AWS EC2 & GCP Compute Engine) using Auto Scaling Groups, Grafana, Loki, and Prometheus",
		},
		stack:    []string{"FastAPI", "AWS (Lambda/Athena/Glue/SQS/ECS/EC2/RDS)", "GCP (BigQuery/Compute Engine)", "Azure (ARM/Entra ID)", "Terraform", "Grafana/Loki/Prometheus", "LangChain", "Pandas/PyArrow"},
		tagStyle: func(s string) string { return sTagCyan.Render(s) },
	},
	{
		role: "Full-Stack Developer (Contract)", company: "Adfolks  ☁  Dubai Govt CDA Client",
		period: "Dec 2025", note: "Remote · Contract",
		bullets: []string{
			"Developed a bilingual (Arabic/English) event and quiz management platform supporting the Guinness World Record Emirati Sign Language initiative",
			"Built secure authentication/authorization pipelines, admin panels, and reCAPTCHA v2 verification flows in Next.js",
			"Developed a dynamic event capacity tracker and progressive quiz validation engine for event attendees",
			"Engineered a serverless PDF certificate generation service using headless Chrome on the backend to dynamically render and issue official Arabic/English certificates",
			"Deployed and managed application containers on Microsoft Azure cloud infrastructure using Docker",
		},
		stack:    []string{"Next.js", "PostgreSQL", "SendGrid", "reCAPTCHA v2", "Headless Chrome", "Azure", "Docker"},
		tagStyle: func(s string) string { return sTagOrange.Render(s) },
	},
	{
		role: "Contract Full-Stack Developer", company: "Exotic-Green  🇦🇹  Austria",
		period: "2024", note: "Sole Developer · Remote · Part-time Contract",
		bullets: []string{
			"Designed and built a full warehouse management system, executing a full-stack migration across multiple phases",
			"Phase 1: Developed a FastAPI backend (SQLAlchemy, Alembic, JWT) with AWS Cognito, and a Next.js 14 frontend using NextAuth v5 (beta) and Google Sign-On",
			"Phase 2: Added webcam barcode scanning integration via ZXing-JS, Zod schema validation, and redesigned UI with React & shadcn",
			"Frappe Migration: Led transition of the entire codebase to the Frappe framework, deploying with Neon DB (Serverless Postgres), Redis, Nginx, and Frappe's native cookie-based authentication",
		},
		stack:    []string{"Frappe", "FastAPI", "Next.js 14-16", "Neon DB", "Redis", "AWS Cognito", "Nginx", "Zod", "ZXing-JS"},
		tagStyle: func(s string) string { return sTagGreen.Render(s) },
	},
	{
		role: "Full-Stack Developer", company: "Xmigrate  🌐",
		period: "Jun – Nov 2023", note: "Remote",
		bullets: []string{
			"Engineered core FastAPI backend modules managing organization, blueprint, and VM migration lifecycles",
			"Integrated Keycloak OAuth2/OIDC SSO with custom themes and PostgreSQL token exchange",
			"Built Next.js 14 dashboards featuring React Flow topology maps and ApexCharts visualization",
			"Polished responsive SaaS interface utilizing Radix UI, TanStack Table, and Framer Motion",
			"Deployed SaaS frontend on Cloudflare and validated VM migration workflows end-to-end",
		},
		stack:    []string{"Python", "FastAPI", "Next.js 14", "TypeScript", "Keycloak", "PostgreSQL", "AWS ECS Fargate", "Cloudflare"},
		tagStyle: func(s string) string { return sTagPurple.Render(s) },
	},
	{
		role: "Web Developer Intern", company: "Xmigrate  🌐",
		period: "May – Jun 2023", note: "Remote · Internship",
		bullets: []string{
			"Developed FastAPI endpoints for the cloud migration backend, mapping relational data models",
			"Contributed to API–frontend integration and end-to-end data flow validation",
		},
		stack:    []string{"Python", "FastAPI", "REST API", "Git"},
		tagStyle: func(s string) string { return sTagPurple.Render(s) },
	},
}

var projects = []project{
	{
		icon: "☁", name: "Multi-Cloud Cost Management Platform", org: "CloudPositive",
		desc:  "Enterprise SaaS for cost governance across AWS, Azure & GCP. Per-tenant schema isolation, 20+ SQS-orchestrated pipelines, secretless multi-cloud onboarding (IAM/service-accounts/Azure-AD), OpenSearch alerting, GPT-4o-mini AI cost estimation PoC.",
		stack: "Python · FastAPI · React 18 · AWS (ECS,RDS,SQS,Lambda,OpenSearch) · GCP (BigQuery,IAM) · Azure (Cost Mgmt,ARM) · MySQL · Terraform · Docker · OpenAI",
	},
	{
		icon: "🏭", name: "Warehouse Management System", org: "Exotic-Green, Austria — Sole Developer",
		desc:  "Full-stack WMS built independently for an Austrian supermarket chain. Highlights: APScheduler auto-compliance logging, webcam barcode scanning, PDF reports, v2 rebuild in Next.js 16 with Vitest + Playwright + web-vitals performance monitoring.",
		stack: "Python · FastAPI · Next.js 16 · TypeScript · PostgreSQL · Redis · AWS Cognito · Docker",
	},
	{
		icon: "🤖", name: "AI Medicine Reminder Bot", org: "Personal · AWS Durable Functions (re:Invent 2025)",
		desc:  "Serverless Telegram bot on AWS Durable Functions. Two-Lambda arch: stateless webhook gateway + stateful durable function managing the full reminder lifecycle via checkpoint/replay — no DB, queues, or schedulers. Telegram update_id as execution name gives free idempotency. Amazon Bedrock Nova Lite (multimodal) for prescription parsing.",
		stack: "Python 3.13 · AWS Durable Functions SDK · Amazon Bedrock Nova Lite · AWS Lambda · Telegram Bot API",
	},
	{
		icon: "🇦🇪", name: "Dubai CDA Sign Language Platform", org: "Dubai Government CDA (via Adfolks)",
		desc:  "Bilingual EN/AR (RTL) event portal supporting Dubai's Guinness World Record Emirati Sign Language initiative. Features next-auth sign-in/up flows, reCAPTCHA v2 verification, admin analytics dashboards, capacity-tracked events, and a progressive quiz engine. Includes a backend PDF generator using headless Chrome to issue bilingual participation certificates.",
		stack: "Next.js · PostgreSQL · SendGrid · reCAPTCHA v2 · Headless Chrome · Microsoft Azure · Docker",
	},
	{
		icon: "🔀", name: "Xmigrate eBPF Replicator", org: "Xmigrate",
		desc:  "Live block-level VM disk replication tool using eBPF to detect source changes. Multi-channel WebSocket Go dispatcher, lightweight C-shared migration plugins (AWS/Azure/GCP), and a Next.js 14 topology dashboard.",
		stack: "Go · eBPF · Next.js 14 · Keycloak · WebSocket",
	},
	{
		icon: "⛪", name: "Parish Directory REST API", org: "Personal",
		desc:  "REST API for a Syro-Malabar Roman Catholic parish. 5-level hierarchy (Parish→Ward→Family→Household→Member), bilingual EN/ML content, full-text search, RBAC with row-level security, audit logging. Built to deepen Go + system design skills.",
		stack: "Go · Gin · PostgreSQL · SQLX · JWT · Zerolog",
	},
}

var skillBars = []struct {
	name string
	pct  int
	col  lipgloss.Color
}{
	{"Python / FastAPI", 95, cPurple},
	{"AWS             ", 90, cYellow},
	{"Next.js / React ", 85, cCyan},
	{"Docker / K8s    ", 85, lipgloss.Color("#2496ed")},
	{"TypeScript      ", 82, lipgloss.Color("#3178c6")},
	{"GCP             ", 80, cCyan},
	{"Azure           ", 78, lipgloss.Color("#0089d6")},
	{"Terraform       ", 75, cGreen},
	{"AI / LLM        ", 72, cPink},
	{"Go              ", 65, cCyan},
}

var skillCats = []struct {
	cat   string
	items []string
	sty   lipgloss.Style
	icon  string
}{
	{"Backend", []string{"Python", "FastAPI", "Flask", "Django", "Frappe", "Go (Gin)", "Node.js", "TypeScript", "Pandas/PyArrow", "Headless Chrome", "REST APIs", "Microservices", "WebSocket"}, sPink, "⬡"},
	{"Frontend", []string{"Next.js 14/15/16", "React.js", "Tailwind CSS", "shadcn/ui", "Radix UI", "MUI", "Zod", "ZXing-JS"}, sCyan, "◈"},
	{"Cloud & DevOps", []string{"AWS (ECS,RDS,Lambda,Cognito,SQS,S3,Athena,OpenSearch)", "GCP (BigQuery,IAM,GKE)", "Azure (Cost Mgmt,ARM,Multi-tenant)", "Docker", "Terraform", "Kubernetes", "Helm", "Ansible", "GitHub Actions", "Grafana/Loki/Prometheus"}, sYellow, "☁"},
	{"Databases", []string{"PostgreSQL", "Neon DB", "MySQL", "SQLAlchemy", "MongoDB", "OpenSearch", "Redis"}, sGreen, "◉"},
	{"Auth & Security", []string{"OAuth2", "OIDC", "JWT", "AWS Cognito", "Keycloak", "Secretless Architecture", "Azure AD Admin Consent", "Multi-tenant RBAC"}, sOrange, "🔐"},
	{"AI / ML", []string{"OpenAI SDK", "Amazon Bedrock", "TensorFlow/Keras", "OpenCV", "LangChain", "Stable Diffusion"}, sPurple, "✦"},
}

// ─────────────────────────────────────────────────────────────── app state ────

type appState int

const (
	stateMatrix  appState = iota // synthwave intro
	stateBoot                    // boot sequence
	stateLogoIn                  // logo typewriter
	stateMain                    // main interactive TUI
)

type tickMsg time.Time
type matrixTickMsg time.Time
type bootTickMsg time.Time
type logoTickMsg time.Time

// ──────────────────────────────────────────────────────────────── tab enum ────

type tab int

const (
	tabAbout tab = iota
	tabExp
	tabProjects
	tabSkills
	tabContact
	tabCount
)

var tabNames = []string{"whoami", "experience", "projects", "skills", "contact"}
var tabIcons = []string{"◉", "◈", "★", "⬡", "✉"}
var tabColors = []lipgloss.Color{cGreen, cCyan, cYellow, cPurple, cPink}

// ──────────────────────────────────────────────────────────────────── model ──

type model struct {
	state     appState
	w, h      int
	matFrame  int
	bootIdx   int
	logoPos   int
	activeTab tab
	vp        viewport.Model
	frame     int
	glitchOn  bool
	dirty     bool
	startTime time.Time
	qrBitmap  [][]bool
	// Pre-allocated grid reused each draw frame to avoid GC pressure.
	grid [][]string
}

func newModel(w, h int) model {
	m := model{
		state:     stateMatrix,
		w:         w,
		h:         h,
		frame:     0,
		dirty:     true,
		startTime: time.Now(),
	}
	if qr, err := qrcode.New("https://github.com/DrUnkeN-SoUL", qrcode.Medium); err == nil {
		m.qrBitmap = qr.Bitmap()
	}
	return m
}

func (m *model) getViewportHeight() int {
	headerH := lipgloss.Height(logo) + 3 // gradLine + line1 + line2
	h := m.h - headerH - 4               // tabBar(2) + statusBar(2)
	if h < 1 {
		return 1
	}
	return h
}

// ─────────────────────────────────────────────── synthwave helpers ────────────

// hash32 is a fast integer hash with strong avalanche properties (MurmurHash3
// finalizer). It breaks the grid regularity that a simple (r*a + c*b) % N
// produces, giving a pseudo-random star field without visible banding.
func hash32(x uint32) uint32 {
	x ^= x >> 16
	x *= 0x45d9f3b
	x ^= x >> 16
	x *= 0x45d9f3b
	x ^= x >> 16
	return x
}

func cellHash(r, c int) uint32 {
	return hash32(uint32(r)*2654435761 ^ uint32(c)*2246822519)
}

// sunColor returns the classic retrowave vertical gradient:
// Magenta (#ff00ff) → Hot pink (#ff33aa) → Orange (#ff6600) → Yellow (#ffee00).
// pct 0.0 = top of sun, 1.0 = bottom at horizon.
func sunColor(pct float64) lipgloss.Color {
	switch {
	case pct < 0.33:
		t := pct / 0.33
		g := int(t * 51)        // 0x00 → 0x33
		b := int(255 - t*85)    // 0xff → 0xaa
		return lipgloss.Color(fmt.Sprintf("#ff%02x%02x", g, b))
	case pct < 0.66:
		t := (pct - 0.33) / 0.33
		g := int(51 + t*51)     // 0x33 → 0x66
		b := int(170 - t*170)   // 0xaa → 0x00
		return lipgloss.Color(fmt.Sprintf("#ff%02x%02x", g, b))
	default:
		t := (pct - 0.66) / 0.34
		g := int(102 + t*136)   // 0x66 → 0xee
		return lipgloss.Color(fmt.Sprintf("#ff%02x00", g))
	}
}

// groundColor returns a cyan→purple gradient for the perspective grid.
// t=0 is at the horizon (far, dim), t=1 is at the bottom (close, bright).
func groundColor(t float64) lipgloss.Color {
	if t > 1 {
		t = 1
	}
	rr := int(t * 128)       // 0 → 128
	gg := int(255 - t*255)   // 255 → 0   (green drops out)
	if gg < 0 {
		gg = 0
	}
	// Result: cyan (#00ffff) → purple (#8000ff)
	return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", rr, gg, 255))
}

// ──────────────────────────────────────────────────────── synthwave draw ────

func (m *model) resetGrid() [][]string {
	if len(m.grid) != m.h || (m.h > 0 && len(m.grid[0]) != m.w) {
		m.grid = make([][]string, m.h)
		for i := range m.grid {
			m.grid[i] = make([]string, m.w)
		}
	}
	for r := range m.grid {
		for c := range m.grid[r] {
			m.grid[r][c] = " "
		}
	}
	return m.grid
}

func (m *model) drawMatrix() string {
	if m.w == 0 || m.h == 0 {
		return ""
	}

	grid := m.resetGrid()

	horizon := m.h / 2
	vX := m.w / 2

	// Sun geometry — sits fully above the horizon.
	sunRadiusY := m.h / 4
	if sunRadiusY < 3 {
		sunRadiusY = 3
	}
	sunRadiusX := int(float64(sunRadiusY) * 2.4)
	sunY := horizon - 1

	m.drawStars(grid, horizon, vX, sunY, sunRadiusX, sunRadiusY)
	m.drawGroundGrid(grid, horizon, vX)
	m.drawSun(grid, horizon, vX, sunY, sunRadiusX, sunRadiusY)

	var sb strings.Builder
	sb.Grow(m.h * (m.w*4 + 1))
	for r := range grid {
		sb.WriteString(strings.Join(grid[r], ""))
		sb.WriteByte('\n')
	}
	return sb.String()
}

// drawStars renders a twinkling star field in the sky region (y < horizon).
// Uses cellHash for placement so stars never appear in wave patterns.
func (m *model) drawStars(grid [][]string, horizon, vX, sunY, sunRX, sunRY int) {
	// Phase-sequenced characters: dim→medium→bright→medium→dim gives a smooth
	// pulse instead of a hard on/off blink.
	starChars := []string{" ", ".", "·", "·", "⋆", "✧", "✦", "✧", "⋆", "·"}
	starColors := []lipgloss.Color{cDim, cDim, cDim2, cDim2, cWhite, cCyan, cPink, cCyan, cDim2, cDim}

	for r := 0; r < horizon; r++ {
		for c := 0; c < m.w; c++ {
			// Exclude the sun ellipse (with a thin dark halo at 1.1).
			ddx := float64(c-vX) / float64(sunRX)
			ddy := float64(r-sunY) / float64(sunRY)
			if ddx*ddx+ddy*ddy < 1.1 {
				continue
			}

			h := cellHash(r, c)
			// Fixed density threshold (~3% of cells become stars).
			// A single constant threshold avoids the row-varying density that
			// reintroduced banding in the previous version.
			if h > 0x07FFFFFF {
				continue
			}

			// Per-star phase offset from bits 8..12 of its hash so no two
			// neighbors are in sync with each other.
			phaseOffset := int((h >> 8) & 0x1F)
			phase := (m.matFrame/5 + phaseOffset) % len(starChars)

			colIdx := int((h >> 16) % uint32(len(starColors)))
			grid[r][c] = lipgloss.NewStyle().Foreground(starColors[colIdx]).Render(starChars[phase])
		}
	}
}

// drawSun renders the classic retrowave sun: solid filled ellipse with a
// magenta→yellow vertical gradient and animated venetian-blind scanlines in
// the lower half. A neon pink glow line sits just below the disc.
func (m *model) drawSun(grid [][]string, horizon, vX, sunY, sunRX, sunRY int) {
	for r := sunY - sunRY; r <= sunY; r++ {
		if r < 0 || r >= m.h {
			continue
		}

		dy := float64(r - sunY)
		t := 1.0 - (dy/float64(sunRY))*(dy/float64(sunRY))
		if t <= 0 {
			continue
		}
		widthAtR := math.Sqrt(t) * float64(sunRX)

		pct := float64(r-(sunY-sunRY)) / float64(sunRY)
		col := sunColor(pct)
		left := int(math.Round(float64(vX) - widthAtR))
		right := int(math.Round(float64(vX) + widthAtR))

		for c := left; c <= right; c++ {
			if c < 0 || c >= m.w {
				continue
			}
			// Soft anti-aliased edge: use ▓ on the outermost column.
			if c == left || c == right {
				grid[r][c] = lipgloss.NewStyle().Foreground(col).Render("▓")
			} else {
				grid[r][c] = lipgloss.NewStyle().Foreground(col).Bold(true).Render("█")
			}
		}
	}

	// Horizon glow line with INITIALIZING text.
	rimRow := sunY + 1
	if rimRow >= 0 && rimRow < m.h {
		spinChars := []string{"⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷"}
		spin := spinChars[m.matFrame%len(spinChars)]
		text := fmt.Sprintf(" %s INITIALIZING %s ", spin, spin)
		runes := []rune(text)
		textW := len(runes)
		startC := vX - textW/2
		endC := vX + textW/2

		left := vX - sunRX
		right := vX + sunRX

		for c := left; c <= right; c++ {
			if c < 0 || c >= m.w {
				continue
			}
			if c >= startC && c < endC {
				idx := c - startC
				ch := runes[idx]
				switch {
				case strings.ContainsRune("⣾⣽⣻⢿⡿⣟⣯⣷", ch):
					grid[rimRow][c] = styleGreen.Render(spin)
				case ch >= 'A' && ch <= 'Z':
					grid[rimRow][c] = styleCyan.Render(string(ch))
				default:
					grid[rimRow][c] = lipgloss.NewStyle().Foreground(cWhite).Bold(true).Render(string(ch))
				}
			}
		}
	}
}

// drawGroundGrid renders the perspective-projected neon grid on the ground
// plane below the horizon. Horizontal lines animate toward the viewer.
// Color transitions from cyan at the horizon to purple in the foreground.
func (m *model) drawGroundGrid(grid [][]string, horizon, vX int) {
	gridSpeed := float64(m.matFrame) * 0.15
	maxDy := float64(m.h-horizon) + 1

	for r := horizon; r < m.h; r++ {
		dy := float64(r-horizon) + 0.5
		z := gridZScale / dy
		isHorizLine := math.Mod(z+gridSpeed, 1.0) < gridLineThick

		// Hoist color outside the inner loop — it only depends on r.
		gridCol := groundColor(dy / maxDy)

		for c := 0; c < m.w; c++ {
			slope := float64(c-vX) / dy
			isVertLine := math.Mod(math.Abs(slope), vertLineSlope) < vertLineTol

			switch {
			case isHorizLine && isVertLine:
				grid[r][c] = lipgloss.NewStyle().Foreground(gridCol).Bold(true).Render("┼")
			case isHorizLine:
				grid[r][c] = lipgloss.NewStyle().Foreground(gridCol).Render("─")
			case isVertLine:
				grid[r][c] = lipgloss.NewStyle().Foreground(gridCol).Render("│")
			}
		}
	}
}



// drawDialog renders the central holographic initializing label with an
// animated braille spinner.
func (m *model) drawDialog(grid [][]string, horizon, vX int) {
	spinChars := []string{"⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷"}
	spin := spinChars[m.matFrame%len(spinChars)]

	// Single content line: spinner + label + spinner.
	contentLines := [][]rune{
		[]rune(fmt.Sprintf(" %s INITIALIZING %s ", spin, spin)),
	}
	// Pulse spinner rune set for fast lookup.
	isSpinner := func(r rune) bool {
		return strings.ContainsRune("⣾⣽⣻⢿⡿⣟⣯⣷", r)
	}

	boxW := dialogWidth
	boxH := dialogHeight
	oY := horizon - boxH/2 + 2
	oX := vX - boxW/2

	for r := oY; r < oY+boxH; r++ {
		if r < 0 || r >= m.h {
			continue
		}
		for c := oX; c < oX+boxW; c++ {
			if c < 0 || c >= m.w {
				continue
			}

			isTop    := r == oY
			isBot    := r == oY+boxH-1
			isLeft   := c == oX
			isRight  := c == oX+boxW-1

			// Borders.
			switch {
			case isTop && isLeft:
				grid[r][c] = styleCyan.Render("╭")
			case isTop && isRight:
				grid[r][c] = styleCyan.Render("╮")
			case isBot && isLeft:
				grid[r][c] = styleCyan.Render("╰")
			case isBot && isRight:
				grid[r][c] = styleCyan.Render("╯")
			case isTop || isBot:
				grid[r][c] = styleCyan.Render("─")
			case isLeft || isRight:
				grid[r][c] = styleCyan.Render("│")
			default:
				contentRow := r - oY - 1
				if contentRow < 0 || contentRow >= len(contentLines) {
					continue
				}
				line := contentLines[contentRow]
				idx := c - oX - 1
				if idx < 0 || idx >= len(line) {
					continue
				}
					ch := line[idx]
				switch {
				case isSpinner(ch):
					grid[r][c] = styleGreen.Render(spin)
				case ch >= 'A' && ch <= 'Z':
					grid[r][c] = styleCyan.Render(string(ch))
				default:
					grid[r][c] = lipgloss.NewStyle().Foreground(cWhite).Bold(true).Render(string(ch))
				}
			}
		}
	}
}

// ──────────────────────────────────────────────────────────────── boot view ──

func (m *model) drawBoot() string {
	var sb strings.Builder

	title := lipgloss.NewStyle().
		Foreground(cBg).Background(cPurple).Bold(true).
		Padding(0, 2).
		Render("  ◈  MATHEWS SHAJI  ·  SSH PORTFOLIO  ◈  ")
	sb.WriteString("\n" + lipgloss.NewStyle().Width(m.w).Align(lipgloss.Center).Render(title) + "\n\n")

	spinners := []string{"⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷"}
	spin := sGreen.Render(spinners[m.frame%len(spinners)])

	for i, bl := range bootSequence {
		tagStyle := lipgloss.NewStyle().
			Foreground(cBg).Background(bl.col).Bold(true).
			Padding(0, 1)
		tag := tagStyle.Render(bl.tag)

		var line string
		if i < m.bootIdx {
			checkBadge := lipgloss.NewStyle().Foreground(cGreen).Bold(true).Render("✓")
			line = "  " + tag + "  " + checkBadge + "  " + sDim2.Render(bl.msg)
		} else if i == m.bootIdx {
			line = "  " + tag + "  " + spin + "  " + sWhite.Bold(true).Render(bl.msg)
		} else {
			line = "  " + sDim.Render(fmt.Sprintf("[%s]", bl.tag)) + "  " + sDim.Render(bl.msg)
		}
		sb.WriteString(line + "\n")
	}

	pct := float64(m.bootIdx) / float64(len(bootSequence))
	bw := m.w - 12
	if bw < 10 {
		bw = 10
	}
	filled := int(float64(bw) * pct)
	if filled > bw {
		filled = bw
	}

	gradientCols := []lipgloss.Color{cPurple, cCyan, cGreen}
	var barSB strings.Builder
	for i := 0; i < filled; i++ {
		cidx := int(float64(i) / float64(bw) * float64(len(gradientCols)-1))
		if cidx >= len(gradientCols) {
			cidx = len(gradientCols) - 1
		}
		barSB.WriteString(lipgloss.NewStyle().Foreground(gradientCols[cidx]).Render("█"))
	}
	barSB.WriteString(sDim.Render(strings.Repeat("░", bw-filled)))

	pctStr := fmt.Sprintf(" %3d%% ", int(pct*100))
	pctBadge := lipgloss.NewStyle().Foreground(cBg).Background(cGreen).Bold(true).Render(pctStr)

	usedLines := 1 + 1 + 2 + len(bootSequence)
	neededLines := 1
	if m.bootIdx == len(bootSequence) {
		neededLines += 2
	}
	padLines := m.h - usedLines - neededLines
	if padLines < 1 {
		padLines = 1
	}
	sb.WriteString(strings.Repeat("\n", padLines))
	sb.WriteString(fmt.Sprintf("  %s  %s\n", barSB.String(), pctBadge))

	if m.bootIdx == len(bootSequence) {
		sb.WriteString("\n" + lipgloss.NewStyle().Width(m.w).Align(lipgloss.Center).
			Render(sDim2.Render("Press any key to skip animations ···")) + "\n")
	}

	return sb.String()
}

// ──────────────────────────────────────────────────────────── logo typewriter ──

func (m *model) drawLogoIn() string {
	chars := []rune(logo)
	end := m.logoPos
	if end > len(chars) {
		end = len(chars)
	}
	visible := string(chars[:end])

	lines := strings.Split(visible, "\n")
	var coloured strings.Builder
	for i, line := range lines {
		if i == 0 {
			coloured.WriteString(line)
		} else {
			gradIdx := (i - 1) % len(logoGradient)
			coloured.WriteString("\n" + lipgloss.NewStyle().Foreground(logoGradient[gradIdx]).Bold(true).Render(line))
		}
	}

	cursors := []string{"▌", "█", "▐", "░"}
	cursor := ""
	if m.logoPos < len(chars) {
		cursor = lipgloss.NewStyle().Foreground(cGreen).Bold(true).Render(cursors[m.frame%len(cursors)])
	}
	return "\n" + coloured.String() + cursor
}

// ──────────────────────────────────────────────────────────── main TUI view ──

func (m *model) buildMainContent() string {
	switch m.activeTab {
	case tabAbout:
		return m.renderAbout()
	case tabExp:
		return m.renderExperience()
	case tabProjects:
		return m.renderProjects()
	case tabSkills:
		return m.renderSkills()
	case tabContact:
		return m.renderContact()
	default:
		return ""
	}
}

func sectionRule(title string, col lipgloss.Color, icon string, w int) string {
	label := "  " + lipgloss.NewStyle().Foreground(col).Bold(true).Render(icon+" "+title) + "  "
	lw := lipgloss.Width(label)
	totalLine := w - lw
	if totalLine < 2 {
		totalLine = 2
	}
	leftLen := totalLine / 2
	rightLen := totalLine - leftLen
	leftLine := lipgloss.NewStyle().Foreground(cDim).Render(strings.Repeat("─", leftLen))
	rightLine := lipgloss.NewStyle().Foreground(col).Render(strings.Repeat("─", rightLen))
	return "\n" + leftLine + label + rightLine + "\n\n"
}

func (m *model) renderAbout() string {
	w := m.w - 4
	var sb strings.Builder

	greetCols := []lipgloss.Color{cPurple, cCyan, cGreen, cYellow, cPink}
	roles := []string{
		"BACKEND ENGINEER",
		"CLOUD ARCHITECT",
		"SAAS BUILDER",
		"GO & PYTHON DEVELOPER",
		"AI SYSTEM INTEGRATOR",
	}
	roleIdx := (m.frame / 15) % len(roles)
	roleCol := greetCols[roleIdx%len(greetCols)]
	roleBlock := lipgloss.NewStyle().
		Foreground(cBg).Background(roleCol).Bold(true).
		Padding(0, 3).
		Render("  ❮  " + roles[roleIdx] + "  ❯  ")
	sb.WriteString("\n  " + roleBlock + "\n\n")

	summary := "Backend-focused full-stack engineer with " + sPurple.Bold(true).Render("3+ years") + " of production-grade SaaS development.\n" +
		"Expert in " + sCyan.Bold(true).Render("Python/FastAPI") + " distributed systems, " + sYellow.Bold(true).Render("secretless multi-cloud onboarding") + " (AWS · GCP · Azure),\n" +
		"and modern " + sGreen.Bold(true).Render("Next.js") + " frontends. Proven track record shipping complete products independently."

	sb.WriteString(lipgloss.NewStyle().
		Border(lipgloss.ThickBorder()).BorderForeground(cPurple).
		Padding(1, 3).Width(w).Render(summary) + "\n\n")

	// Marquee — single-pass token replacement to avoid substring corruption.
	// (e.g. "GO" matching inside "POSTGRESQL" when done with sequential ReplaceAll)
	marqueeRaw := "FASTAPI    ✦    REACT    ✦    SQS    ✦    OPENSEARCH    ✦    TERRAFORM    ✦    OPENAI    ✦    GO    ✦    EBPF    ✦    NEXT.JS    ✦    KEYCLOAK    ✦    WEBSOCKET    ✦    FRAMER MOTION    ✦    REDIS    ✦    POSTGRESQL    ✦    ZXING    ✦    VITEST    ✦    I18N    ✦    SENDGRID    ✦    AZURE    ✦    DOCKER    ✦    PYTHON    ✦    DURABLE FUNCTIONS    ✦    BEDROCK NOVA    ✦    LAMBDA    ✦    TELEGRAM API    ✦    TENSORFLOW/KERAS    ✦    OPENCV    ✦    FLASK    ✦    NUMPY    ✦    "
	scrolled := getMarqueeString(marqueeRaw, w, m.frame)
	styledScrolled := applyMarqueeStyles(scrolled)

	marqueeBar := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(cAccent).
		Foreground(cDim2).
		Width(w).
		Render(styledScrolled)
	sb.WriteString(marqueeBar + "\n\n")

	stats := []struct {
		n, l   string
		col    lipgloss.Color
		solid  string
		hollow string
	}{
		{"3+", "years in prod", cYellow, "⚡", "⚡"},
		{"3", "clouds mastered", cCyan, "✦", "✧"},
		{"20+", "data pipelines", cPurple, "⬢", "⬡"},
		{"6", "SaaS apps shipped", cGreen, "★", "☆"},
	}

	var statCols []string
	for _, s := range stats {
		pulseIcon := []string{s.solid, s.hollow}[m.frame/6%2]
		line1 := centerPadLine(pulseIcon, 20)
		line2 := centerPadLine(s.n, 20)
		line3 := centerPadLine(s.l, 20)
		styledLine1 := lipgloss.NewStyle().Foreground(s.col).Bold(true).Render(line1)
		styledLine2 := lipgloss.NewStyle().Foreground(s.col).Bold(true).Render(line2)
		styledLine3 := sDim2.Render(line3)
		cardContent := styledLine1 + "\n" + styledLine2 + "\n" + styledLine3
		statCols = append(statCols, lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).BorderForeground(s.col).
			Padding(0, 1).Render(cardContent))
	}

	var cardsLayout string
	switch {
	case w >= 105:
		row := statCols[0]
		for i := 1; i < len(statCols); i++ {
			row = joinHorizontalStrings("   ", row, statCols[i])
		}
		totalW := lipgloss.Width(row)
		pad := (w - totalW) / 2
		if pad < 0 {
			pad = 0
		}
		cardsLayout = padMultiline(row, pad)
	case w >= 51:
		row1 := joinHorizontalStrings("   ", statCols[0], statCols[1])
		row2 := joinHorizontalStrings("   ", statCols[2], statCols[3])
		pad1 := (w - lipgloss.Width(row1)) / 2
		pad2 := (w - lipgloss.Width(row2)) / 2
		if pad1 < 0 {
			pad1 = 0
		}
		if pad2 < 0 {
			pad2 = 0
		}
		cardsLayout = padMultiline(row1, pad1) + "\n\n" + padMultiline(row2, pad2)
	default:
		var stacked []string
		for _, col := range statCols {
			pad := (w - lipgloss.Width(col)) / 2
			if pad < 0 {
				pad = 0
			}
			stacked = append(stacked, padMultiline(col, pad))
		}
		cardsLayout = strings.Join(stacked, "\n\n")
	}
	sb.WriteString(cardsLayout + "\n\n")

	facts := []struct {
		icon, label, val string
		col              lipgloss.Color
	}{
		{"▸", "Currently", "Sole Dev @ Exotic-Green Austria  +  Backend Eng @ CloudPositive", cGreen},
		{"▸", "Specialty", "Secretless multi-cloud onboarding · multi-tenant FastAPI · SQS pipelines", cCyan},
		{"▸", "AI Tooling", "OpenAI SDK · Amazon Bedrock Nova Lite · LangChain · Stable Diffusion", cPurple},
		{"▸", "Education", "BCA · Mahatma Gandhi University, Kerala · 2023", cYellow},
		{"▸", "Languages", "English (Fluent) · Malayalam (Native) · Hindi (Conversational)", cOrange},
		{"▸", "Open to", "Remote contracts & full-time backend/cloud engineering roles", cPink},
	}
	factW := w - 6
	var flines []string
	for _, f := range facts {
		iconStr := lipgloss.NewStyle().Foreground(f.col).Bold(true).Render(" " + f.icon + " ")
		labelStr := sWhite.Bold(true).Render(f.label + ": ")
		prefixLen := 3 + len(f.label) + 2
		valW := factW - prefixLen
		if valW < 10 {
			valW = 10
		}
		wrapped := wrap(f.val, valW)
		lines := strings.Split(wrapped, "\n")
		var valBuilder strings.Builder
		for i, line := range lines {
			styledLine := lipgloss.NewStyle().Foreground(f.col).Render(line)
			if i == 0 {
				valBuilder.WriteString(iconStr + labelStr + styledLine)
			} else {
				valBuilder.WriteString("\n" + strings.Repeat(" ", prefixLen) + styledLine)
			}
		}
		flines = append(flines, valBuilder.String())
	}
	sb.WriteString(lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).BorderForeground(cGreen).
		Padding(0, 2).Width(w).
		Render(strings.Join(flines, "\n")) + "\n")

	return sb.String()
}

func (m *model) renderExperience() string {
	w := m.w - 4
	var sb strings.Builder

	expBorderColors := []lipgloss.Color{cGreen, cCyan, cPurple, cPurple}
	expNumColors := []lipgloss.Color{cGreen, cCyan, cPurple, cPurple}

	for idx, e := range experiences {
		borderCol := expBorderColors[idx%len(expBorderColors)]
		numCol := expNumColors[idx%len(expNumColors)]

		var indicator string
		if idx == 0 || idx == 1 {
			pulseFrames := []string{"◉ ACTIVE", "○ ACTIVE", "◉ ACTIVE"}
			indicator = "  " + lipgloss.NewStyle().
				Foreground(cBg).Background(cGreen).Bold(true).
				Padding(0, 1).
				Render(pulseFrames[(m.frame/8)%len(pulseFrames)])
		}

		availW := w - 4
		numBadge := lipgloss.NewStyle().Foreground(cBg).Background(numCol).Bold(true).Padding(0, 1).Render(fmt.Sprintf(" %02d ", idx+1))
		titleLine := numBadge + "  " +
			lipgloss.NewStyle().Foreground(numCol).Bold(true).Render(wrap(e.role, availW/2)) +
			indicator +
			"\n     " + sDim2.Render("@") + "  " + sCyan.Bold(true).Render(wrap(e.company, availW/2)) +
			"\n     " + sDim.Render("[") + sYellow.Render(e.period) + sDim.Render("]") +
			"  " + sDim2.Italic(true).Render(e.note)

		var body strings.Builder
		body.WriteString("\n")
		bulletW := availW - 4
		for _, b := range e.bullets {
			bullet := lipgloss.NewStyle().Foreground(borderCol).Bold(true).Render("  ▸ ")
			wrapped := wrap(b, bulletW)
			lines := strings.Split(wrapped, "\n")
			for i, line := range lines {
				if i == 0 {
					body.WriteString(bullet + sWhite.Render(line) + "\n")
				} else {
					body.WriteString("    " + sWhite.Render(line) + "\n")
				}
			}
		}
		tags := make([]string, len(e.stack))
		for i, t := range e.stack {
			tags[i] = e.tagStyle(t)
		}
		body.WriteString("\n  " + wrapTags(tags, e.stack, availW-4))

		sb.WriteString(lipgloss.NewStyle().
			Border(lipgloss.ThickBorder()).BorderForeground(borderCol).
			Padding(0, 1).Width(w).
			Render(titleLine+"\n"+body.String()) + "\n")

		if idx < len(experiences)-1 {
			connector := lipgloss.NewStyle().Foreground(borderCol).Align(lipgloss.Center).Width(w).Render("│\n│\n▼")
			sb.WriteString(connector + "\n")
		} else {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

func (m *model) renderProjects() string {
	w := m.w - 4
	var sb strings.Builder

	projectBorderCols := []lipgloss.Color{cCyan, cPurple, cPink, cYellow, cGreen, cOrange}
	tagStyles := []lipgloss.Style{sTagPurple, sTagGreen, sTagYellow, sTagOrange, sTagPink, sTagCyan}

	for i, p := range projects {
		borderCol := projectBorderCols[i%len(projectBorderCols)]
		textW := w - 6
		orgW := textW - 6

		numBadge := lipgloss.NewStyle().
			Foreground(cBg).Background(borderCol).Bold(true).Padding(0, 1).
			Render(fmt.Sprintf(" %d ", i+1))

		var highlightBadge string
		if i == 0 || i == 3 {
			highlightBadge = "  " + lipgloss.NewStyle().
				Foreground(cBg).Background(cGold).Bold(true).
				Padding(0, 1).
				Render("★ HIGHLIGHT")
		}

		titleLine := numBadge + "  " + sGold.Render(p.icon) + "  " +
			lipgloss.NewStyle().Foreground(borderCol).Bold(true).Render(p.name) +
			highlightBadge + "\n" +
			"      " + sDim2.Italic(true).Render(wrap(p.org, orgW))

		body := "\n" + sWhite.Render(wrap(p.desc, textW)) + "\n\n"
		wrappedStack := wrap(p.stack, textW-8)
		stackLines := strings.Split(wrappedStack, "\n")
		for idx, line := range stackLines {
			styledLine := tagStyles[i%len(tagStyles)].Render(line)
			if idx == 0 {
				body += sDim2.Render("Stack  ") + styledLine
			} else {
				body += "\n       " + styledLine
			}
		}

		sb.WriteString(lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).BorderForeground(borderCol).
			Padding(0, 2).Width(w).
			Render(titleLine+"\n"+body) + "\n\n")
	}
	return sb.String()
}

func (m *model) renderSkills() string {
	w := m.w - 4
	var sb strings.Builder

	sb.WriteString(sectionRule("PROFICIENCY LEVELS", cPurple, "⬡", m.w-2))

	barW := 36
	var bars strings.Builder
	for si, s := range skillBars {
		filled := barW * s.pct / 100
		shimmerPos := (m.frame/2 + si*4) % (barW + 8)

		var barStr strings.Builder
		for bi := 0; bi < barW; bi++ {
			if bi < filled {
				if bi == shimmerPos || bi == shimmerPos-1 {
					barStr.WriteString(lipgloss.NewStyle().Foreground(cWhite).Bold(true).Render("█"))
				} else {
					barStr.WriteString(lipgloss.NewStyle().Foreground(s.col).Render("█"))
				}
			} else {
				barStr.WriteString(sDim.Render("░"))
			}
		}

		pctBadge := lipgloss.NewStyle().Foreground(s.col).Bold(true).Render(fmt.Sprintf("%3d%%", s.pct))
		bars.WriteString(fmt.Sprintf("  %s %s %s\n",
			sWhite.Render(s.name),
			barStr.String(),
			pctBadge))
	}
	sb.WriteString(lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).BorderForeground(cPurple).
		Padding(1, 2).Width(w).Render(bars.String()) + "\n\n")

	sb.WriteString(sectionRule("RADAR METRICS AXIS", cGreen, "★", m.w-2))

	pulseDot := []string{"●", "○"}[m.frame/6%2]
	rBackend := lipgloss.NewStyle().Foreground(cPurple).Bold(true).Render(pulseDot)
	rCloud := lipgloss.NewStyle().Foreground(cYellow).Bold(true).Render(pulseDot)
	rSecurity := lipgloss.NewStyle().Foreground(cOrange).Bold(true).Render(pulseDot)
	rAI := lipgloss.NewStyle().Foreground(cPink).Bold(true).Render(pulseDot)

	topStepChar := []string{"│", "│", "│", "│"}
	bottomStepChar := []string{"│", "│", "│", "╵"}
	topStepChar[3] = rBackend
	bottomStepChar[2] = rSecurity

	leftSteps := make([]string, 10)
	for i := range leftSteps {
		leftSteps[i] = "─"
	}
	leftSteps[6] = rAI
	leftAxisStr := ""
	for i := 9; i >= 0; i-- {
		leftAxisStr += leftSteps[i]
	}

	rightSteps := make([]string, 10)
	for i := range rightSteps {
		rightSteps[i] = "─"
	}
	rightSteps[8] = rCloud
	rightAxisStr := strings.Join(rightSteps, "")

	radarGrid := fmt.Sprintf(`
                    [BACKEND] (95%%)
                        %s
                     .  %s  .
                  .     %s     .
               .        %s        .
(72%%) [AI]    %s┼%s  [CLOUD] (90%%)
               .        %s        .
                  .     %s     .
                     .  %s  .
                        %s
                   [SECURITY] (78%%)
`,
		topStepChar[3], topStepChar[2], topStepChar[1], topStepChar[0],
		leftAxisStr, rightAxisStr,
		bottomStepChar[0], bottomStepChar[1], bottomStepChar[2], bottomStepChar[3],
	)

	lines := strings.Split(radarGrid, "\n")
	maxW := 50
	padWidth := (w - maxW) / 2
	if padWidth < 0 {
		padWidth = 0
	}
	padding := strings.Repeat(" ", padWidth)
	for i, line := range lines {
		lines[i] = padding + line
	}

	sb.WriteString(lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).BorderForeground(cGreen).
		Padding(1, 2).Width(w).Render(strings.Join(lines, "\n")) + "\n\n")

	sb.WriteString(sectionRule("CORE SKILLSETS", cCyan, "◈", m.w-2))

	for _, cat := range skillCats {
		tags := make([]string, len(cat.items))
		for i, item := range cat.items {
			tags[i] = lipgloss.NewStyle().
				Foreground(cat.sty.GetForeground()).
				Padding(0, 1).
				Render(item)
		}
		colBorder := cat.sty.GetForeground()
		header := lipgloss.NewStyle().Foreground(colBorder).Bold(true).Render("  " + cat.icon + "  " + cat.cat)
		availW := w - 4
		content := header + "\n  " + wrapTags(tags, cat.items, availW)
		sb.WriteString(lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).BorderForeground(colBorder).
			Padding(0, 1).Width(w).Render(content) + "\n")
	}
	return sb.String()
}

func (m *model) renderContact() string {
	w := m.w - 4

	// ── animated name in header ──────────────────────────────────────────────
	name := "Mathews Shaji"
	if m.glitchOn {
		glitchChars := "▓▒░█▀▄#@!$%"
		glitchRunes := []rune(glitchChars)
		rname := []rune(name)
		pos := rand.Intn(len(rname))
		pos2 := rand.Intn(len(rname))
		rname[pos] = glitchRunes[rand.Intn(len(glitchRunes))]
		if pos2 != pos {
			rname[pos2] = glitchRunes[rand.Intn(len(glitchRunes))]
		}
		name = sRed.Bold(true).Render(string(rname))
	} else {
		nameCols := []lipgloss.Color{cPurple, "#c9a0ff", "#d8b4fe", cPink, cCyan, "#c9a0ff", cPurple}
		name = lipgloss.NewStyle().Foreground(nameCols[m.frame/4%len(nameCols)]).Bold(true).Render(name)
	}

	// fancy separator line in title box
	sep := lipgloss.NewStyle().Foreground(cPurple).Render(strings.Repeat("─", w-12))

	titleBox := lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).BorderForeground(cPurple).
		Padding(1, 4).Align(lipgloss.Center).Width(w).
		Render(
			name + "\n" +
				sDim2.Render("Backend-Leaning Full-Stack Developer") + "\n" +
				sep + "\n" +
				sDim.Render("Kochi, Kerala, India"),
		)

	// ── contact items ─────────────────────────────────────────────────────────
	type contactItem struct {
		icon, label, val string
		col              lipgloss.Color
	}
	contacts := []contactItem{
		{"@", "Email", "mathewshaji96@gmail.com", cCyan},
		{"~", "Location", "Kochi, Kerala, India", cYellow},
		{"◈", "GitHub", "github.com/DrUnkeN-SoUL", cGreen},
		{"◈", "LinkedIn", "linkedin.com/in/mathews-shaji", cPurple},
	}

	// width of the contact box inner area for dividers
	contactBoxInnerW := w/2 - 8 // approximate inner width after border+padding
	divider := lipgloss.NewStyle().Foreground(cDim).Render(strings.Repeat("·", contactBoxInnerW))

	var contactLines []string
	contactLines = append(contactLines, "") // blank line before first item
	for i, c := range contacts {
		iconStyle := lipgloss.NewStyle().Foreground(c.col).Bold(true)
		labelStyle := sWhite.Copy().Bold(true)
		valStyle := lipgloss.NewStyle().Foreground(c.col).Underline(true)

		icon := iconStyle.Render(" " + c.icon + " ")
		label := labelStyle.Render(fmt.Sprintf("%-10s", c.label))
		val := valStyle.Render(c.val)
		row := icon + "  " + label + "  " + val
		contactLines = append(contactLines, row)
		// add a dim divider between items (not after last)
		if i < len(contacts)-1 {
			contactLines = append(contactLines, divider)
		}
	}

	respBadge := lipgloss.NewStyle().
		Foreground(cBg).Background(cGreen).Bold(true).
		Padding(0, 2).
		Render("⚡ Usually responds within 24h")

	openToWorkBadge := lipgloss.NewStyle().
		Foreground(cBg).Background(cPurple).Bold(true).
		Padding(0, 2).
		Render("◈ Open to opportunities")

	// ── contact content ──────────────────────────────────────────────────────
	contactContent := strings.Join(contactLines, "\n")
	contactContentH := lipgloss.Height(contactContent)

	// ── animated SCAN ME ─────────────────────────────────────────────────────
	scanPatterns := []string{
		"S C A N   M E",
		"s c a n   m e",
		"S.c.A.n   M.e",
		"» S C A N   M E «",
		"· s c a n   m e ·",
		"▸ S C A N   M E ◂",
	}
	scanText := scanPatterns[m.frame%len(scanPatterns)]
	scanMe := lipgloss.NewStyle().
		Foreground(cPurple).Bold(true).
		Align(lipgloss.Center).
		Render(scanText)

	// ── QR block ─────────────────────────────────────────────────────────────
	qrBlock := scanMe + "\n\n" + strings.TrimRight(m.renderQR(), "\n")
	qrH := lipgloss.Height(qrBlock)

	// ── sizing ────────────────────────────────────────────────────────────────
	// Height: use the taller inner height so both boxes match.
	// contact inner height = contactContentH (7) + 1 (badge row) = 8 lines.
	// qr inner height = qrH (16) lines.
	innerH := contactContentH + 1
	if qrH > innerH {
		innerH = qrH
	}

	// Cap to viewport so the bottom border is always visible (no scroll needed).
	// Total rendered: "\n"(1) + titleBox + "\n\n"(2) + box outer(innerH + 2 borders) = vh
	vh := m.getViewportHeight()
	titleBoxH := lipgloss.Height(titleBox)
	maxH := vh - titleBoxH - 5 // 1 + 2 newlines + 2 border lines
	
	// Enforce that the box must at least fit the contact content and badge row (8 lines)
	// and the QR code box (qrH) so they stay the same height and contents never overflow.
	minRequiredH := contactContentH + 1
	if qrH > minRequiredH {
		minRequiredH = qrH
	}
	if maxH < minRequiredH {
		maxH = minRequiredH
	}
	if maxH > 0 && innerH > maxH {
		innerH = maxH
	}

	// Width: default 50/50 split of the available inner width.
	// Total width available for inner boxes: w - 6 (2 borders left, 2 borders right, 2 gap)
	availInnerW := w - 6
	if availInnerW < 10 {
		availInnerW = 10
	}
	leftW := availInnerW / 2
	badgeRowW := lipgloss.Width(openToWorkBadge+"  "+respBadge) + 4 // +4 for padding
	if badgeRowW > leftW {
		leftW = badgeRowW
	}
	rightW := availInnerW - leftW

	// ── contact box ───────────────────────────────────────────────────────────
	spacer := innerH - contactContentH - 1 // 1 = badge row
	if spacer < 1 {
		spacer = 1
	}

	contactBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).BorderForeground(cGreen).
		Padding(0, 2).Width(leftW).Height(innerH).
		AlignVertical(lipgloss.Top).
		Render(contactContent +
			"\n" + strings.Repeat("\n", spacer-1) +
			openToWorkBadge + "  " + respBadge)

	// ── QR box ─────────────────────────────────────────────────────────────────
	qrBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).BorderForeground(cPurple).
		Padding(0, 1).Width(rightW).Height(innerH).
		Align(lipgloss.Center).AlignVertical(lipgloss.Top).
		Render(qrBlock)

	content := joinHorizontalStrings("  ", contactBox, qrBox)

	return "\n" + titleBox + "\n\n" + content
}

// qrGradientColor returns a muted synthwave gradient based on a 0..1 position.
// Interpolates dark purple → dark teal → dark cyan → dark pink.
func qrGradientColor(t float64) lipgloss.Color {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	type rgb struct{ r, g, b int }
	stops := []rgb{
		{0xbd, 0x93, 0xf9}, // purple
		{0x8b, 0xe9, 0xfd}, // cyan
		{0x50, 0xfa, 0x7b}, // green
		{0xff, 0x79, 0xc6}, // pink
	}
	n := len(stops) - 1
	idx := int(t * float64(n))
	if idx >= n {
		idx = n - 1
	}
	localT := t*float64(n) - float64(idx)
	a, b := stops[idx], stops[idx+1]
	rr := int(float64(a.r) + (float64(b.r)-float64(a.r))*localT)
	gg := int(float64(a.g) + (float64(b.g)-float64(a.g))*localT)
	bb := int(float64(a.b) + (float64(b.b)-float64(a.b))*localT)
	return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", rr, gg, bb))
}

func (m *model) renderQR() string {
	bitmap := m.qrBitmap
	if len(bitmap) == 0 {
		return sDim2.Render("  (QR unavailable)\n")
	}

	rows := len(bitmap)
	cols := len(bitmap[0])

	// Strip the quiet zone the library bakes into the bitmap.
	startR, endR := 0, rows-1
	for startR < rows {
		any := false
		for c := 0; c < cols; c++ {
			if bitmap[startR][c] { any = true; break }
		}
		if any { break }
		startR++
	}
	for endR > startR {
		any := false
		for c := 0; c < cols; c++ {
			if bitmap[endR][c] { any = true; break }
		}
		if any { break }
		endR--
	}
	startC, endC := 0, cols-1
	for startC < cols {
		any := false
		for r := startR; r <= endR; r++ {
			if bitmap[r][startC] { any = true; break }
		}
		if any { break }
		startC++
	}
	for endC > startC {
		any := false
		for r := startR; r <= endR; r++ {
			if bitmap[r][endC] { any = true; break }
		}
		if any { break }
		endC--
	}

	// Build trimmed bitmap (no quiet zone).
	trimH := endR - startR + 1
	trimW := endC - startC + 1
	padded := make([][]bool, trimH)
	for i := range padded {
		padded[i] = bitmap[startR+i][startC : startC+trimW]
	}
	// Pad height to even for 2-rows-per-line rendering.
	for len(padded)%2 != 0 {
		padded = append(padded, make([]bool, trimW))
	}

	h := len(padded)
	w := len(padded[0])

	shimmerRow := (m.frame * 2) % (h + 10)

	var inner strings.Builder
	for r := 0; r < h; r += 2 {
		for c := 0; c < w; c++ {
			top := padded[r][c]
			bot := r+1 < h && padded[r+1][c]

			t := (float64(r)/float64(h) + float64(c)/float64(w)) / 2.0
			gradCol := qrGradientColor(t)

			isShimmer := r == shimmerRow || r+1 == shimmerRow

			var darkSty lipgloss.Style
			if isShimmer {
				darkSty = lipgloss.NewStyle().Foreground(cWhite).Bold(true)
			} else {
				darkSty = lipgloss.NewStyle().Foreground(gradCol)
			}

			switch {
			case top && bot:
				inner.WriteString(darkSty.Render("█"))
			case top && !bot:
				inner.WriteString(darkSty.Render("▀"))
			case !top && bot:
				inner.WriteString(darkSty.Render("▄"))
			default:
				inner.WriteString(" ")
			}
		}
		inner.WriteString("\n")
	}

	qr := strings.TrimRight(inner.String(), "\n")

	return qr
}

// ────────────────────────────────────────────────────────── tab bar + frame ──

func (m *model) renderLogoAnimated() string {
	lines := strings.Split(logo, "\n")
	var sb strings.Builder
	shift := m.frame / 20
	for i, line := range lines {
		if line == "" {
			sb.WriteString(strings.Repeat(" ", m.w) + "\n")
			continue
		}
		gradIdx := (i + shift) % len(logoGradient)
		sb.WriteString(
			lipgloss.NewStyle().
				Foreground(logoGradient[gradIdx]).Bold(true).
				Width(m.w).
				Render(line) + "\n")
	}
	return sb.String()
}

func (m *model) drawHeader() string {
	left := lipgloss.NewStyle().
		Foreground(cBg).Background(cPurple).Bold(true).
		Padding(0, 2).
		Render("  ◈  MATHEWS SHAJI  ")
	center := lipgloss.NewStyle().
		Foreground(cWhite).
		Padding(0, 1).
		Render("Backend-Leaning Full-Stack Developer")
	right := lipgloss.NewStyle().
		Foreground(cYellow).Bold(true).
		Padding(0, 2).
		Render("Kochi, Kerala  ◈")

	centerW := m.w - lipgloss.Width(left) - lipgloss.Width(right)
	if centerW < 0 {
		centerW = 0
	}
	centerPad := lipgloss.NewStyle().Width(centerW).Render(center)
	line1 := lipgloss.NewStyle().Width(m.w).Render(left + centerPad + right)

	var gradLine strings.Builder
	for i := 0; i < m.w; i++ {
		cidx := (i + m.frame/4) % len(logoGradient)
		gradLine.WriteString(lipgloss.NewStyle().Foreground(logoGradient[cidx]).Render("━"))
	}

	breadcrumb := lipgloss.NewStyle().Foreground(cAccent).Render("  ~ / home / mathews / portfolio / ") +
		lipgloss.NewStyle().Foreground(tabColors[m.activeTab]).Bold(true).Render(tabNames[m.activeTab])

	links := lipgloss.NewStyle().
		Foreground(cAccent).
		Padding(0, 2).
		Render("github: ") +
		lipgloss.NewStyle().Foreground(cOrange).Render("github.com/DrUnkeN-SoUL") +
		lipgloss.NewStyle().Foreground(cAccent).Padding(0, 2).Render("  linkedin: ") +
		lipgloss.NewStyle().Foreground(cOrange).Render("linkedin.com/in/mathews-shaji")

	gap := m.w - lipgloss.Width(links) - lipgloss.Width(breadcrumb)
	if gap < 0 {
		gap = 0
	}
	line2 := links + strings.Repeat(" ", gap) + breadcrumb

	return m.renderLogoAnimated() + gradLine.String() + "\n" + line1 + "\n" + line2
}

func (m *model) drawTabBar() string {
	var parts []string
	for i, name := range tabNames {
		col := tabColors[i]
		icon := tabIcons[i]
		keyHint := fmt.Sprintf("[%d]", i+1)
		if tab(i) == m.activeTab {
			parts = append(parts, lipgloss.NewStyle().
				Foreground(cBg).Background(col).Bold(true).
				Padding(0, 2).
				Render(fmt.Sprintf("%s  %s %s", icon, keyHint, strings.ToUpper(name))))
		} else {
			parts = append(parts, lipgloss.NewStyle().
				Foreground(col).
				Padding(0, 2).
				Render(fmt.Sprintf("%s  %s %s", icon, keyHint, name)))
		}
	}
	tabs := lipgloss.JoinHorizontal(lipgloss.Top, parts...)
	tabsW := lipgloss.Width(tabs)
	if tabsW < m.w {
		tabs += lipgloss.NewStyle().Width(m.w - tabsW).Render("")
	}
	border := lipgloss.NewStyle().Foreground(tabColors[m.activeTab]).Width(m.w).Render(strings.Repeat("─", m.w))
	return tabs + "\n" + border
}

func (m *model) drawStatusBar() string {
	spinners := []string{"⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷"}
	spin := lipgloss.NewStyle().Foreground(cGreen).Bold(true).Render(spinners[m.frame%len(spinners)])

	live := lipgloss.NewStyle().Foreground(cBg).Background(cGreen).Bold(true).Padding(0, 1).Render(" LIVE ")
	hints := sDim2.Render(" ↑↓/jk scroll  ·  1-5 tabs  ·  Tab/ShiftTab  ·  q quit ")

	uptime := time.Since(m.startTime).Round(time.Second)
	dateTimeStr := time.Now().Format("2006-01-02 15:04:05")
	uptimeStr := fmt.Sprintf("UPTIME: %s", uptime)
	statusRight := lipgloss.NewStyle().Foreground(cAccent).Render(fmt.Sprintf("%s  │  %s  │  ", dateTimeStr, uptimeStr))

	// ScrollPercent returns NaN when there is nothing to scroll.
	pctScroll := m.vp.ScrollPercent()
	pct := 100
	if pctScroll == pctScroll { // false only for NaN
		pct = int(pctScroll * 100)
		if pct < 0 || pct > 100 {
			pct = 100
		}
	}
	pctStyle := lipgloss.NewStyle().Foreground(cBg).Background(tabColors[m.activeTab]).Bold(true).Padding(0, 1)
	pctBadge := pctStyle.Render(fmt.Sprintf(" %3d%% ", pct))

	left := "  " + spin + " " + live + hints
	right := statusRight + pctBadge + "  "

	gap := m.w - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 0 {
		gap = 0
	}

	topBorder := lipgloss.NewStyle().Foreground(tabColors[m.activeTab]).Width(m.w).Render(strings.Repeat("─", m.w))
	bar := lipgloss.NewStyle().Width(m.w).Render(left + strings.Repeat(" ", gap) + right)
	return topBorder + "\n" + bar
}

func (m model) View() string {
	switch m.state {
	case stateMatrix:
		return m.drawMatrix()
	case stateBoot:
		return m.drawBoot()
	case stateLogoIn:
		return m.drawLogoIn() + "\n\n" + lipgloss.NewStyle().
			Foreground(cGreen).Bold(true).
			Render("  ▸▸▸  Compiling profile  ···")
	case stateMain:
		header := m.drawHeader()
		tabBar := m.drawTabBar()
		vpView := m.vp.View()
		status := m.drawStatusBar()
		return header + "\n" + tabBar + "\n" + vpView + "\n" + status
	}
	return ""
}

// ───────────────────────────────────────────────────────── update / commands ──

func (m model) Init() tea.Cmd {
	return tea.Tick(tickInterval, func(t time.Time) tea.Msg { return matrixTickMsg(t) })
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		if m.state == stateMain {
			m.vp.Width = m.w
			m.vp.Height = m.getViewportHeight()
			m.vp.SetContent(m.buildMainContent())
		}
		return m, nil

	case matrixTickMsg:
		if m.state == stateMatrix {
			m.frame++
			m.matFrame++
			if m.matFrame >= matrixDuration {
				m.state = stateBoot
				return m, tea.Batch(
					tea.Tick(bootTickInterval, func(t time.Time) tea.Msg { return bootTickMsg(t) }),
					tea.Tick(tickInterval, func(t time.Time) tea.Msg { return tickMsg(t) }),
				)
			}
			return m, tea.Tick(tickInterval, func(t time.Time) tea.Msg { return matrixTickMsg(t) })
		}

	case bootTickMsg:
		if m.state == stateBoot {
			if m.bootIdx < len(bootSequence) {
				m.bootIdx++
				if m.bootIdx >= len(bootSequence) {
					m.state = stateLogoIn
					return m, tea.Tick(logoTickInterval, func(t time.Time) tea.Msg { return logoTickMsg(t) })
				}
				return m, tea.Tick(bootTickInterval, func(t time.Time) tea.Msg { return bootTickMsg(t) })
			}
		}

	case logoTickMsg:
		if m.state == stateLogoIn {
			m.logoPos += 4
			if m.logoPos >= len([]rune(logo)) {
				m.state = stateMain
				m.activeTab = tabAbout
				m.vp = viewport.New(m.w, m.getViewportHeight())
				m.vp.SetContent(m.buildMainContent())
				return m, nil
			}
			return m, tea.Tick(logoTickInterval, func(t time.Time) tea.Msg { return logoTickMsg(t) })
		}

	case tickMsg:
		m.frame++
		if m.state == stateMain && m.activeTab == tabContact {
			m.glitchOn = rand.Intn(15) == 0
		}
		if m.state == stateMain {
			m.vp.SetContent(m.buildMainContent())
		}
		return m, tea.Tick(tickInterval, func(t time.Time) tea.Msg { return tickMsg(t) })

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.state != stateMain {
			// Skip animations on any keypress.
			m.state = stateMain
			m.activeTab = tabAbout
			m.vp = viewport.New(m.w, m.getViewportHeight())
			m.vp.SetContent(m.buildMainContent())
			return m, nil
		}
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "1":
			m.activeTab = tabAbout
			m.vp.GotoTop()
		case "2":
			m.activeTab = tabExp
			m.vp.GotoTop()
		case "3":
			m.activeTab = tabProjects
			m.vp.GotoTop()
		case "4":
			m.activeTab = tabSkills
			m.vp.GotoTop()
		case "5":
			m.activeTab = tabContact
			m.vp.GotoTop()
		case "tab":
			m.activeTab = (m.activeTab + 1) % tabCount
			m.vp.GotoTop()
		case "shift+tab":
			m.activeTab = (m.activeTab - 1 + tabCount) % tabCount
			m.vp.GotoTop()
		default:
			var cmd tea.Cmd
			m.vp, cmd = m.vp.Update(msg)
			return m, cmd
		}
		m.vp.SetContent(m.buildMainContent())
		return m, nil
	}
	return m, nil
}

// ──────────────────────────────────────────────────────────────── ssh server ──

func makeSessionRenderer(s ssh.Session) *lipgloss.Renderer {
	renderer := bm.MakeRenderer(s)
	renderer.SetColorProfile(termenv.TrueColor)
	return renderer
}

func teaHandler(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	pty, _, _ := s.Pty()
	w, h := pty.Window.Width, pty.Window.Height
	if w == 0 {
		w = 80
	}
	if h == 0 {
		h = 24
	}
	renderer := makeSessionRenderer(s)
	lipgloss.SetDefaultRenderer(renderer)
	return newModel(w, h), []tea.ProgramOption{tea.WithAltScreen()}
}

func main() {
	host := os.Getenv("SSH_HOST")
	if host == "" {
		host = "0.0.0.0"
	}

	port := os.Getenv("SSH_PORT")
	if port == "" {
		port = defaultPort
	}
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	hostKeyPath := os.Getenv("SSH_HOST_KEY")
	if hostKeyPath == "" {
		hostKeyPath = ".ssh/portfolio_ed25519"
	}

	keyDir := filepath.Dir(hostKeyPath)
	if err := os.MkdirAll(keyDir, 0700); err != nil {
		log.Fatal("mkdir host key dir", "err", err)
	}

	srv, err := wish.NewServer(
		wish.WithAddress(fmt.Sprintf("%s:%s", host, port)),
		wish.WithHostKeyPath(hostKeyPath),
		wish.WithMiddleware(
			bm.Middleware(teaHandler),
			activeterm.Middleware(),
			lm.Middleware(),
		),
	)
	if err != nil {
		log.Fatal("failed to create server", "err", err)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	log.Info("🚀 SSH Portfolio", "host", host, "port", port)
	log.Info("Connect", "cmd", fmt.Sprintf("ssh %s -p %s -o StrictHostKeyChecking=no", host, port))

	go func() {
		if err = srv.ListenAndServe(); err != nil {
			log.Error("server exited", "err", err)
		}
	}()
	<-done
	ctx, cancel := context.WithTimeout(context.Background(), gracefulShutdown)
	defer cancel()
	log.Info("SSH portfolio server shutting down gracefully …")
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("shutdown error", "err", err)
	}
	log.Info("Bye 👋")
}

// ──────────────────────────────────────────────────────────────── utilities ──

// minInt returns the smaller of two ints.
// Named clearly to avoid confusion with the clamping direction.
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// runeLen returns the number of Unicode code points in s.
// It is intentionally not called "runeWidth" because it does not account for
// double-width CJK characters — for the ASCII-heavy content in this app that
// distinction does not matter, but the name should not mislead.
func runeLen(s string) int {
	return len([]rune(s))
}

func wrap(s string, w int) string {
	if w <= 0 {
		return s
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return ""
	}
	var b strings.Builder
	lineLen := 0
	for _, wrd := range words {
		wordLen := runeLen(wrd)
		if lineLen > 0 && lineLen+1+wordLen > w {
			b.WriteString("\n" + wrd)
			lineLen = wordLen
		} else if lineLen > 0 {
			b.WriteString(" " + wrd)
			lineLen += 1 + wordLen
		} else {
			b.WriteString(wrd)
			lineLen = wordLen
		}
	}
	return b.String()
}

func wrapTags(tags []string, items []string, w int) string {
	if len(tags) == 0 {
		return ""
	}
	var b strings.Builder
	lineLen := 0
	for i, tag := range tags {
		tagW := runeLen(items[i]) + 2
		if lineLen > 0 && lineLen+1+tagW > w {
			b.WriteString("\n  " + tag)
			lineLen = 2 + tagW
		} else if lineLen > 0 {
			b.WriteString(" " + tag)
			lineLen += 1 + tagW
		} else {
			b.WriteString(tag)
			lineLen = tagW
		}
	}
	return b.String()
}

func getMarqueeString(text string, width int, frame int) string {
	runes := []rune(text)
	n := len(runes)
	if n == 0 {
		return ""
	}
	offset := frame % n
	var b strings.Builder
	for i := 0; i < width; i++ {
		b.WriteRune(runes[(offset+i)%n])
	}
	return b.String()
}

// applyMarqueeStyles renders a scrolling marquee string with per-token colors
// in a single pass. Tokens are matched longest-first to prevent shorter tokens
// (e.g. "GO") from matching inside longer ones (e.g. "POSTGRESQL").
func applyMarqueeStyles(s string) string {
	type token struct {
		word  string
		style lipgloss.Style
	}
	// Ordered longest-first to prevent prefix collisions.
	tokens := []token{
		{"DURABLE FUNCTIONS", sOrange.Bold(true)},
		{"FRAMER MOTION", sPink.Bold(true)},
		{"TENSORFLOW/KERAS", sPurple.Bold(true)},
		{"TELEGRAM API", sOrange.Bold(true)},
		{"BEDROCK NOVA", sOrange.Bold(true)},
		{"POSTGRESQL", sGreen.Bold(true)},
		{"OPENSEARCH", sPurple.Bold(true)},
		{"WEBSOCKET", sPink.Bold(true)},
		{"TERRAFORM", sGreen.Bold(true)},
		{"KEYCLOAK", sPink.Bold(true)},
		{"SENDGRID", sOrange.Bold(true)},
		{"NEXT.JS", sGreen.Bold(true)},
		{"FASTAPI", sCyan.Bold(true)},
		{"LAMBDA", sOrange.Bold(true)},
		{"DOCKER", sGreen.Bold(true)},
		{"PYTHON", sPurple.Bold(true)},
		{"OPENCV", sPurple.Bold(true)},
		{"OPENAI", sYellow.Bold(true)},
		{"REDIS", sPink.Bold(true)},
		{"REACT", sCyan.Bold(true)},
		{"VITEST", sGreen.Bold(true)},
		{"AZURE", sYellow.Bold(true)},
		{"FLASK", sPink.Bold(true)},
		{"NUMPY", sPurple.Bold(true)},
		{"ZXING", sYellow.Bold(true)},
		{"EBPF", sPurple.Bold(true)},
		{"I18N", sOrange.Bold(true)},
		{"SQS", sCyan.Bold(true)},
		{"GO", sCyan.Bold(true)},
		{"✦", sGreen.Bold(true)},
	}

	var out strings.Builder
	runes := []rune(s)
	i := 0
	for i < len(runes) {
		matched := false
		sub := string(runes[i:])
		for _, tok := range tokens {
			if strings.HasPrefix(sub, tok.word) {
				out.WriteString(tok.style.Render(tok.word))
				i += len([]rune(tok.word))
				matched = true
				break
			}
		}
		if !matched {
			out.WriteRune(runes[i])
			i++
		}
	}
	return out.String()
}

// centerPadLine pads a plain-text line to exactly width runes, centered.
// Uses rune slicing (not byte slicing) to avoid corrupting multi-byte chars.
func centerPadLine(line string, width int) string {
	runes := []rune(line)
	visualW := len(runes)
	if visualW >= width {
		return string(runes[:width])
	}
	leftPad := (width - visualW) / 2
	rightPad := width - visualW - leftPad
	return strings.Repeat(" ", leftPad) + line + strings.Repeat(" ", rightPad)
}

// joinHorizontalStrings merges multi-line string blocks side by side.
// Short blocks are padded to their own visual width so columns stay aligned.
func joinHorizontalStrings(sep string, blocks ...string) string {
	if len(blocks) == 0 {
		return ""
	}
	var blockLines [][]string
	blockWidths := make([]int, len(blocks))
	maxLines := 0

	for bi, b := range blocks {
		lines := strings.Split(b, "\n")
		blockLines = append(blockLines, lines)
		if len(lines) > maxLines {
			maxLines = len(lines)
		}
		for _, l := range lines {
			if w := lipgloss.Width(l); w > blockWidths[bi] {
				blockWidths[bi] = w
			}
		}
	}

	var result []string
	for i := 0; i < maxLines; i++ {
		var lineParts []string
		for bi, lines := range blockLines {
			if i < len(lines) {
				lineParts = append(lineParts, lines[i])
			} else {
				// Pad missing lines to maintain column alignment.
				lineParts = append(lineParts, strings.Repeat(" ", blockWidths[bi]))
			}
		}
		result = append(result, strings.Join(lineParts, sep))
	}
	return strings.Join(result, "\n")
}

func padMultiline(s string, pad int) string {
	if pad <= 0 {
		return s
	}
	padding := strings.Repeat(" ", pad)
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = padding + line
	}
	return strings.Join(lines, "\n")
}