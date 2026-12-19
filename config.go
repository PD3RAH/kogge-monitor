package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
)

type Band struct {
	Name   string `json:"name"`
	DialHz int64  `json:"dialHz"`
}

// Favoriet is een online SDR die je vaker gebruikt: met één klik staan
// locator en dialfrequentie van de luisterpost goed.
type Favoriet struct {
	Naam string `json:"naam"`
	URL  string `json:"url"`
	Grid string `json:"grid"`
	Dial int64  `json:"dial"`
}

type Config struct {
	// Wie luistert er: een roepnaam (zendamateur) of een luisternummer
	// (SWL, bijvoorbeeld NL-12345). Wordt één keer ingevuld, bij de eerste
	// start. MyCall volgt daaruit en dient alleen om je eigen uitzendingen
	// te herkennen.
	Station string `json:"station"`
	SWL     bool   `json:"swl"`
	MyCall  string `json:"myCall"`
	MyGrid  string `json:"myGrid"`

	// De luisterpost: waar de ontvanger staat en waarop hij is afgestemd.
	PostGrid    string     `json:"postGrid"`
	PostDial    int64      `json:"postDial"`
	PostURL     string     `json:"postURL"`
	Favorieten  []Favoriet `json:"favorieten"`
	Melden      bool       `json:"melden"`
	MeldURL     string     `json:"meldURL"`
	MeldSleutel string     `json:"meldSleutel"`

	Taal         string `json:"taal"`
	UpdateKijken bool   `json:"updateKijken"`
	UpdateURL    string `json:"updateURL"`
	UpdateGezien string `json:"updateGezien"`
	NieuwsGezien string `json:"nieuwsGezien"`

	AudioIn  string `json:"audioIn"`
	AudioOut string `json:"audioOut"`

	RigModel    string `json:"rigModel"`
	RigProtocol string `json:"rigProtocol"` // none, icom, kenwood, yaesu, yaesu-legacy, rigctld
	Port        string `json:"port"`
	Baud        int    `json:"baud"`
	StopBits    int    `json:"stopBits"`
	CIVAddr     int    `json:"civAddr"`
	YaesuDigits int    `json:"yaesuDigits"`
	PTTCmd      string `json:"pttCmd"`
	PTTMethod   string `json:"pttMethod"` // cat, rts, dtr, vox
	PTTPort     string `json:"pttPort"`
	RigctldAddr string `json:"rigctldAddr"`
	DataMode    bool   `json:"dataMode"`
	SetMode     bool   `json:"setMode"`

	Band  string `json:"band"`
	Bands []Band `json:"bands"`

	RxFreq   float64 `json:"rxFreq"`
	TxFreq   float64 `json:"txFreq"`
	TxLevel  float64 `json:"txLevel"`
	TxEven   bool    `json:"txEven"`
	AutoSeq  bool    `json:"autoSeq"`
	Watchdog int     `json:"watchdog"` // minuten
	HoldTx   bool    `json:"holdTx"`

	DemoMode  bool `json:"demoMode"`
	Blanker   bool `json:"blanker"`   // stoorpulsblanker
	Notch     bool `json:"notch"`     // automatische draaggolf-onderdrukking
	Averaging bool `json:"averaging"` // herhaalde uitzendingen optellen

	// KOGGE-CHAT
	Profile    string  `json:"profile"`    // auto, CHAT-W of CHAT-N
	ChatFreq   float64 `json:"chatFreq"`   // audiofrequentie van de laagste toon
	ChatBeacon bool    `json:"chatBeacon"` // periodiek CQ uitzenden
	ChatLevel  int     `json:"chatLevel"`  // -1 = snelheid automatisch
	ChatImg    int     `json:"chatImg"`    // standaard fotoformaat (index)
	ChatImgKB  int     `json:"chatImgKb"`  // bitbudget per foto (bytes)
	Mode       string  `json:"mode"`       // KOGGE-10 of KOGGE-15
}

// Voorstel-dialfrequenties (USB). Proefwaarden buiten de FT8/FT4/JS8-vensters;
// controleer het IARU-bandplan en pas aan in Instellingen > Banden.
func defaultBands() []Band {
	return []Band{
		{"160m", 1843000}, {"80m", 3581000}, {"60m", 5359000}, {"40m", 7051000},
		{"30m", 10133000}, {"20m", 14083000}, {"17m", 18097000}, {"15m", 21083000},
		{"12m", 24917000}, {"10m", 28083000}, {"6m", 50320000},
		{"2m", 144180000}, {"70cm", 432070000}, {"23cm", 1296600000},
	}
}

func defaultConfig() *Config {
	return &Config{
		MyCall: "", MyGrid: "",
		RigProtocol: "none", PTTMethod: "vox", Baud: 19200, StopBits: 1,
		CIVAddr: 0x94, YaesuDigits: 9, PTTCmd: "TX1;", RigctldAddr: "127.0.0.1:4532",
		DataMode: true, SetMode: true,
		Band: "20m", Bands: defaultBands(),
		RxFreq: 1500, TxFreq: 1500, TxLevel: 0.5, TxEven: false, AutoSeq: true,
		Watchdog: 6, DemoMode: false, HoldTx: true, Mode: "CHAT-W", Blanker: true, Notch: true, Averaging: true,
		Melden: false, MeldURL: standaardMeldURL,
		UpdateKijken: true, UpdateURL: standaardUpdateURL,
		Profile: "auto", ChatFreq: 1000, ChatLevel: -1, ChatImg: 1, ChatImgKB: 600,
	}
}

func appDir() string {
	var base string
	if runtime.GOOS == "windows" {
		base = os.Getenv("APPDATA")
	}
	if base == "" {
		base, _ = os.UserConfigDir()
	}
	d := filepath.Join(base, "KOGGEMonitor")
	os.MkdirAll(d, 0o755)
	return d
}

func docDir() string {
	home, _ := os.UserHomeDir()
	d := filepath.Join(home, "Documents", "KOGGE Monitor")
	os.MkdirAll(d, 0o755)
	return d
}

var cfgMu sync.Mutex

func loadConfig() *Config {
	c := defaultConfig()
	b, err := os.ReadFile(filepath.Join(appDir(), "config.json"))
	if err == nil {
		json.Unmarshal(b, c)
	}
	if len(c.Bands) == 0 {
		c.Bands = defaultBands()
	}
	// oude instellingen kenden de VHF/UHF-banden nog niet
	heeft := map[string]bool{}
	for _, b := range c.Bands {
		heeft[b.Name] = true
	}
	for _, b := range defaultBands() {
		if !heeft[b.Name] {
			c.Bands = append(c.Bands, b)
		}
	}
	// een oud instellingenbestand (2.x) had een Station-tabblad met roepnaam;
	// die nemen we over, dan hoeft niemand iets opnieuw in te vullen
	if c.Station == "" && c.MyCall != "" {
		c.Station = strings.TrimSuffix(strings.ToUpper(c.MyCall), "/SDR")
	}
	// altijd in de gewone stand openen; Demo is een knop bovenin
	c.DemoMode = false
	c.normalise()
	return c
}

func saveConfig(c *Config) error {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return schrijfVeilig(filepath.Join(appDir(), "config.json"), b)
}

// schrijfVeilig vervangt pad pas door de nieuwe inhoud als die volledig op
// schijf staat (tijdelijk bestand, Sync, dan hernoemen). Een volle schijf of
// een stroomstoring halverwege laat zo nooit een half bestand achter.
func schrijfVeilig(pad string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(pad), filepath.Base(pad)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, pad)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}

// bewaar slaat de instellingen op en meldt het als dat niet lukt: de
// wijziging werkt dan nu wel, maar is na een herstart weg.
func (e *Engine) bewaar(c *Config) error {
	err := saveConfig(c)
	if err != nil {
		e.setNotice("Instellingen konden niet worden opgeslagen: " + err.Error())
	}
	return err
}

func (c *Config) dialHz() int64 {
	for _, b := range c.Bands {
		if b.Name == c.Band {
			return b.DialHz
		}
	}
	return 14083000
}

// RigPreset vult protocol-instellingen in per model.
type RigPreset struct {
	Brand    string `json:"brand"`
	Model    string `json:"model"`
	Protocol string `json:"protocol"`
	Baud     int    `json:"baud"`
	StopBits int    `json:"stopBits"`
	CIV      int    `json:"civ,omitempty"`
	Digits   int    `json:"digits,omitempty"`
	PTTCmd   string `json:"pttCmd,omitempty"`
	Note     string `json:"note,omitempty"`
}

var rigPresets = []RigPreset{
	{"Icom", "IC-7300", "icom", 19200, 1, 0x94, 0, "", "Menu SET > Connectors > CI-V: CI-V USB Port = Unlink, CI-V USB Baud Rate = 19200, CI-V Transceive = OFF. Zet DATA MOD = USB en gebruik mode USB-D."},
	{"Icom", "IC-9700", "icom", 19200, 1, 0xA2, 0, "", "Menu SET > Connectors > CI-V: CI-V USB Port = Unlink, CI-V USB Baud Rate = 19200, CI-V Transceive = OFF. Zet DATA MOD = USB en gebruik mode USB-D."},
	{"Overig", "Geen CAT (VOX / handmatig)", "none", 0, 1, 0, 0, "", "Zet de frequentie zelf; PTT via VOX of RTS/DTR"},
}

// normalise repareert instellingen die niet kunnen kloppen.
func (c *Config) normalise() {
	c.Station = strings.ToUpper(strings.TrimSpace(c.Station))
	c.SWL = isLuisternummer(c.Station)
	if c.SWL {
		c.MyCall = ""
	} else {
		c.MyCall = c.Station
	}
	c.PostGrid = netteLocator(c.PostGrid)
	if c.MeldURL == "" {
		c.MeldURL = standaardMeldURL
	}
	switch c.Profile {
	case "auto", "CHAT-W", "CHAT-M", "CHAT-N":
	default:
		c.Profile = "auto"
	}
	if !IsChatMode(c.Mode) {
		c.Mode = "CHAT-W"
	}
}

// IsChatMode geeft aan of de modusnaam een KOGGE-CHAT-profiel is.
func IsChatMode(name string) bool {
	return len(name) >= 4 && name[:4] == "CHAT"
}

const standaardMeldURL = "https://koggemode.org/spot/spot.php"
const standaardUpdateURL = "https://koggemode.org/versie.json"

var (
	roepnaamRe = regexp.MustCompile(`^[A-Z0-9]{1,3}[0-9][A-Z0-9]{0,3}[A-Z]$`)
	// luisternummers: NL-12345, DE-E12345, ONL-1234 ... altijd met streepje
	swlRe = regexp.MustCompile(`^[A-Z]{1,5}-[A-Z0-9]{1,8}$`)
	locRe = regexp.MustCompile(`^[A-R]{2}[0-9]{2}([A-X]{2})?$`)
)

func isLuisternummer(s string) bool {
	return swlRe.MatchString(s) && strings.ContainsAny(s, "0123456789")
}

// geldigStation: een roepnaam of een luisternummer.
func geldigStation(s string) bool {
	return roepnaamRe.MatchString(s) || isLuisternummer(s)
}

func netteLocator(g string) string {
	g = strings.ToUpper(strings.TrimSpace(g))
	if !locRe.MatchString(g) {
		return ""
	}
	if len(g) > 4 {
		g = g[:4] + strings.ToLower(g[4:])
	}
	return g
}

// PostID is de naam van deze luisterpost op de kaart: de roepnaam met /SDR
// erachter, of het luisternummer zoals het is.
func (c *Config) PostID() string {
	if c.Station == "" {
		return ""
	}
	if c.SWL {
		return c.Station
	}
	return c.Station + "/SDR"
}

// bandVan geeft de band waarin een dialfrequentie ligt, of "".
func (c *Config) bandVan(hz int64) string {
	for _, b := range hamBanden {
		if hz >= b.lo && hz <= b.hi {
			return b.naam
		}
	}
	return ""
}

var hamBanden = []struct {
	lo, hi int64
	naam   string
}{
	{1810e3, 2000e3, "160m"}, {3500e3, 3800e3, "80m"}, {5351500, 5366500, "60m"},
	{7000e3, 7200e3, "40m"}, {10100e3, 10150e3, "30m"}, {14000e3, 14350e3, "20m"},
	{18068e3, 18168e3, "17m"}, {21000e3, 21450e3, "15m"}, {24890e3, 24990e3, "12m"},
	{28000e3, 29700e3, "10m"}, {50000e3, 54000e3, "6m"}, {70000e3, 70500e3, "4m"},
	{144000e3, 146000e3, "2m"}, {430000e3, 440000e3, "70cm"}, {1240000e3, 1300000e3, "23cm"},
}
