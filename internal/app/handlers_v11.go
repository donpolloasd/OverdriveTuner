package app

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fpsforge/internal/bench"
	"fpsforge/internal/diag"
	"fpsforge/internal/procs"
	"fpsforge/internal/scan"
)

type settings struct {
	TargetHz int    `json:"targetHz"`
	Lang     string `json:"lang"`     // es, en (vacío = según el sistema)
	IntroOff bool   `json:"introOff"` // desactiva la animación de inicio
	IntroVol int    `json:"introVol"` // 0-100
	TourSeen bool   `json:"tourSeen"` // ya vio (o descartó) el recorrido de la primera vez
	TermsOK  bool   `json:"termsOk"`  // aceptó el aviso de responsabilidad de la primera vez
	HzManual bool   `json:"hzManual"` // la frecuencia la fijó el usuario; si no, se usa la máxima que detecta Windows
	// AutoUpdate: instala solo las versiones nuevas que salen en GitHub. Lo elige el usuario en el Setup;
	// si falta (instalaciones anteriores) queda desactivado: ahí solo se actualiza con el Parche.
	AutoUpdate bool `json:"autoUpdate"`

	SeenVersion string          `json:"seenVersion,omitempty"` // última versión cuyas novedades se mostraron
	WizardDone  bool            `json:"wizardDone,omitempty"`  // ya hizo (o salteó) el asistente de primera vez
	RemindOff   bool            `json:"remindOff,omitempty"`   // sin recordatorios de mantenimiento
	LastClean   time.Time       `json:"lastClean,omitempty"`   // última limpieza de temporales
	RemindClean time.Time       `json:"remindClean,omitempty"` // último recordatorio de limpieza
	RemindDrv   time.Time       `json:"remindDrv,omitempty"`   // último recordatorio de driver viejo
	RemindBoot  time.Time       `json:"remindBoot,omitempty"`  // último recordatorio de reiniciar la PC
	UIScale     int             `json:"uiScale,omitempty"`     // tamaño de la interfaz en % (0 = 100)
	Theme       string          `json:"theme,omitempty"`       // vacío (oscuro), light o system (el de Windows)
	Home        []string        `json:"home,omitempty"`        // bloques visibles del Inicio, en orden (vacío = los de siempre)
	LastBuild   int             `json:"lastBuild,omitempty"`   // compilación de Windows vista la última vez
	PrevBuild   int             `json:"prevBuild,omitempty"`   // la anterior, si Windows se actualizó
	BuildAt     time.Time       `json:"buildAt,omitempty"`     // cuándo se notó la actualización de Windows
	UIMode      string          `json:"uiMode,omitempty"`      // simple o advanced (vacío = todavía no se decidió)
	WinFavs     []string        `json:"winFavs,omitempty"`     // opciones de Windows marcadas como favoritas
	Fresh       map[string]bool `json:"fresh,omitempty"`       // pasos marcados en «Después de formatear»
}

// targetHz devuelve los Hz que debería tener el monitor: el valor fijado a mano o, si no hay, el máximo
// que Windows ofrece (0 = no se sabe, no se compara).
func (st settings) targetHz(hw scan.Hardware) int {
	if st.HzManual {
		return st.TargetHz
	}
	if hw.MaxHz >= 30 {
		return hw.MaxHz
	}
	return 0
}

func defaultSettings() settings { return settings{TargetHz: 240, IntroVol: 70} }

func (st *settings) normalize() {
	if st.TargetHz < 30 || st.TargetHz > 1000 {
		st.TargetHz = 240
	}
	if st.Lang != "es" && st.Lang != "en" {
		st.Lang = ""
	}
	if st.IntroVol < 0 || st.IntroVol > 100 {
		st.IntroVol = 70
	}
}

// readSettings lee settings.json de la carpeta de datos (con los valores por defecto si no existe).
func readSettings(dir string) settings {
	st := defaultSettings()
	if b, err := os.ReadFile(filepath.Join(dir, "settings.json")); err == nil {
		_ = json.Unmarshal(b, &st)
	}
	st.normalize()
	return st
}

func writeSettings(dir string, st settings) error {
	st.normalize()
	b, _ := json.Marshal(st)
	_ = os.MkdirAll(dir, 0o755)
	return os.WriteFile(filepath.Join(dir, "settings.json"), b, 0o644)
}

func (s *Server) loadSettings() settings { return readSettings(s.Dir) }

func (s *Server) saveSettings(st settings) error { return writeSettings(s.Dir, st) }

// dataDirs devuelve la carpeta de datos actual (C:\ProgramData\OverdriveTuner) y la de versiones
// anteriores a la 3.1 (C:\ProgramData\FPSForge, del primer nombre del programa).
func dataDirs() (cur, legacy string) {
	if d := os.Getenv("ProgramData"); d != "" {
		return filepath.Join(d, "OverdriveTuner"), filepath.Join(d, "FPSForge")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".overdrivetuner"), filepath.Join(h, ".fpsforge")
}

// DefaultDataDir es la carpeta de datos del programa. Mientras la carpeta vieja no se haya podido mover
// (ver MigrateDataDir), se sigue usando esa para no separar los datos en dos lugares.
func DefaultDataDir() string {
	cur, legacy := dataDirs()
	if !dirExists(cur) && dirExists(legacy) {
		return legacy
	}
	return cur
}

// NeedsMigration dice si todavía hay datos en la carpeta vieja.
func NeedsMigration() bool {
	_, legacy := dataDirs()
	return dirExists(legacy)
}

// MigrateDataDir mueve C:\ProgramData\FPSForge a C:\ProgramData\OverdriveTuner, con todo adentro (ajustes,
// copias de seguridad, benchmarks, historial). Si las dos existen, pasa lo que falta sin pisar nada y
// borra la vieja solo si quedó vacía. Necesita que ningún proceso tenga archivos abiertos ahí (el overlay
// se cierra antes). Devuelve la carpeta que hay que usar.
func MigrateDataDir() (string, error) {
	cur, legacy := dataDirs()
	if !dirExists(legacy) {
		return cur, nil
	}
	if !dirExists(cur) {
		if err := os.Rename(legacy, cur); err != nil {
			return legacy, err
		}
		return cur, nil
	}
	if err := mergeDir(legacy, cur); err != nil {
		return cur, err
	}
	_ = os.Remove(legacy) // solo si quedó vacía
	return cur, nil
}

// mergeDir mueve a dst lo que hay en src y no existe en dst (recorre las subcarpetas).
func mergeDir(src, dst string) error {
	es, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	var first error
	for _, e := range es {
		s, d := filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())
		if _, err := os.Stat(d); err != nil {
			err = os.Rename(s, d)
			if err != nil && first == nil {
				first = err
			}
			continue
		}
		if e.IsDir() && dirExists(d) {
			if err := mergeDir(s, d); err != nil && first == nil {
				first = err
			}
			_ = os.Remove(s)
		}
	}
	return first
}

func dirExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

// AutoUpdateOn dice si las actualizaciones automáticas están activadas en la carpeta de datos (lo usa el Setup).
func AutoUpdateOn(dir string) bool { return readSettings(dir).AutoUpdate }

// SetAutoUpdate guarda la elección de actualizaciones automáticas sin tocar el resto de los ajustes.
func SetAutoUpdate(dir string, on bool) error {
	st := readSettings(dir)
	st.AutoUpdate = on
	return writeSettings(dir, st)
}

// settingsPatch solo cambia los campos que vienen en la petición.
type settingsPatch struct {
	TargetHz *int    `json:"targetHz"`
	Lang     *string `json:"lang"`
	IntroOff *bool   `json:"introOff"`
	IntroVol *int    `json:"introVol"`
	TourSeen *bool   `json:"tourSeen"`
	TermsOK  *bool   `json:"termsOk"`
	HzAuto   *bool   `json:"hzAuto"` // true: vuelve a usar la frecuencia máxima detectada
	// AutoUpdate activa o desactiva las actualizaciones automáticas.
	AutoUpdate *bool `json:"autoUpdate"`

	SeenVersion *string         `json:"seenVersion"`
	WizardDone  *bool           `json:"wizardDone"`
	RemindOff   *bool           `json:"remindOff"`
	UIScale     *int            `json:"uiScale"`
	Theme       *string         `json:"theme"`
	Home        []string        `json:"home"`
	UIMode      *string         `json:"uiMode"`
	Fresh       map[string]bool `json:"fresh"` // pasos de «Después de formatear» (solo los que vienen)
}

// homeBlocks son los bloques que se pueden mostrar en Inicio.
var homeBlocks = map[string]bool{"hero": true, "quick": true, "hardware": true, "recent": true, "status": true}

// freshSteps son los pasos de «Después de formatear» que se pueden marcar a mano.
var freshSteps = map[string]bool{"winupdate": true, "chipset": true, "gpu": true, "runtimes": true, "launchers": true, "bios": true, "profile": true, "restore": true}

func (p settingsPatch) apply(st *settings) string {
	if p.TargetHz != nil {
		if *p.TargetHz < 30 || *p.TargetHz > 1000 {
			return "frecuencia no válida"
		}
		st.TargetHz = *p.TargetHz
		st.HzManual = true
	}
	if p.HzAuto != nil && *p.HzAuto {
		st.HzManual = false
	}
	if p.Lang != nil {
		if *p.Lang != "es" && *p.Lang != "en" && *p.Lang != "" {
			return "idioma no válido"
		}
		st.Lang = *p.Lang
	}
	if p.TourSeen != nil {
		st.TourSeen = *p.TourSeen
	}
	if p.TermsOK != nil {
		st.TermsOK = *p.TermsOK
	}
	if p.IntroOff != nil {
		st.IntroOff = *p.IntroOff
	}
	if p.AutoUpdate != nil {
		st.AutoUpdate = *p.AutoUpdate
	}
	if p.SeenVersion != nil {
		st.SeenVersion = *p.SeenVersion
	}
	if p.WizardDone != nil {
		st.WizardDone = *p.WizardDone
	}
	if p.RemindOff != nil {
		st.RemindOff = *p.RemindOff
	}
	if p.Theme != nil {
		if *p.Theme != "" && *p.Theme != "light" && *p.Theme != "system" {
			return "tema no válido"
		}
		st.Theme = *p.Theme
	}
	if p.UIMode != nil {
		if *p.UIMode != "simple" && *p.UIMode != "advanced" {
			return "modo no válido"
		}
		st.UIMode = *p.UIMode
	}
	if p.Home != nil {
		seen := map[string]bool{}
		for _, b := range p.Home {
			if !homeBlocks[b] || seen[b] {
				return "bloque de Inicio no válido"
			}
			seen[b] = true
		}
		st.Home = p.Home
	}
	if p.UIScale != nil {
		if *p.UIScale < 80 || *p.UIScale > 160 {
			return "tamaño no válido"
		}
		st.UIScale = *p.UIScale
	}
	for k, v := range p.Fresh {
		if !freshSteps[k] {
			return "paso no válido"
		}
		if st.Fresh == nil {
			st.Fresh = map[string]bool{}
		}
		st.Fresh[k] = v
	}
	if p.IntroVol != nil {
		if *p.IntroVol < 0 || *p.IntroVol > 100 {
			return "volumen no válido"
		}
		st.IntroVol = *p.IntroVol
	}
	return ""
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	st := s.loadSettings()
	if r.Method == http.MethodPost {
		var in settingsPatch
		if readJSON(r, &in) != nil {
			fail(w, 400, "petición no válida")
			return
		}
		was := st.AutoUpdate
		if msg := in.apply(&st); msg != "" {
			fail(w, 400, msg)
			return
		}
		if err := s.saveSettings(st); err != nil {
			fail(w, 500, err.Error())
			return
		}
		if st.AutoUpdate && !was && s.Up != nil {
			go s.Up.Cycle(true) // recién activadas: se busca de inmediato, sin esperar a la próxima vuelta
		}
	}
	writeJSON(w, st)
}

// slowDiagTTL es cuánto se reutilizan los chequeos lentos del Diagnóstico: cambian poco (Secure Boot, TPM,
// discos, driver) y cada vuelta tarda unos segundos.
const slowDiagTTL = 10 * time.Minute

// diagChecks arma el Diagnóstico: los chequeos rápidos se hacen siempre y los lentos se reutilizan unos
// minutos (fresh los repite). Así la pestaña abre al instante.
func (s *Server) diagChecks(hw scan.Hardware, hz int, fresh bool) []diag.Check {
	cs := append(diag.Fast(s.Sys, hw, hz), s.slowDiag(hw, fresh)...)
	return append(cs, diag.BIOSGuide(hw))
}

// slowDiag devuelve los chequeos lentos. Si ya se están calculando (por ejemplo, el precálculo que arranca
// al abrir el programa), espera ese resultado en vez de lanzar otro.
func (s *Server) slowDiag(hw scan.Hardware, fresh bool) []diag.Check {
	s.slowMu.Lock()
	defer s.slowMu.Unlock()
	if !fresh && !s.slowAt.IsZero() && time.Since(s.slowAt) < slowDiagTTL {
		return s.slowDg
	}
	s.slowDg, s.slowAt = diag.Slow(s.Sys, hw), time.Now()
	return s.slowDg
}

func (s *Server) handleDiag(w http.ResponseWriter, r *http.Request) {
	fresh := r.URL.Query().Get("fresh") == "1"
	var hw scan.Hardware
	if fresh { // «Volver a revisar»: el escaneo del equipo y los chequeos lentos corren a la vez
		prev, _ := s.hardwareIfReady()
		done := make(chan struct{})
		go func() { s.slowDiag(prev, true); close(done) }()
		hw = s.hardware(true)
		<-done
	} else {
		hw = s.hardware(false)
	}
	st := s.loadSettings()
	hz := st.targetHz(hw)
	cs := s.diagChecks(hw, hz, false) // con fresh, los lentos ya se acaban de calcular
	bad, warn := diag.Summary(cs)
	writeJSON(w, map[string]any{"checks": cs, "bad": bad, "warn": warn, "targetHz": hz, "detectedHz": hw.MaxHz, "manual": st.HzManual})
}

func (s *Server) handleDiagAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
	}
	if r.Method != http.MethodPost || readJSON(r, &req) != nil {
		fail(w, 400, "acción no válida")
		return
	}
	var err error
	switch {
	case req.Action == "open_display":
		err = diag.OpenDisplay(s.Sys)
	case req.Action == "open_bios":
		err = diag.OpenBIOSPage(s.Sys, s.hardware(false).Board)
	case strings.HasPrefix(req.Action, "open_driver_"):
		err = diag.OpenDriverPage(s.Sys, strings.TrimPrefix(req.Action, "open_driver_"))
	default:
		fail(w, 400, "acción no válida")
		return
	}
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (s *Server) handleProcs(w http.ResponseWriter, r *http.Request) {
	ps, err := procs.Top(s.Sys)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, ps)
}

func (s *Server) handleProcKill(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PID  int    `json:"pid"`
		Name string `json:"name"`
	}
	if r.Method != http.MethodPost || readJSON(r, &req) != nil {
		fail(w, 400, "petición no válida")
		return
	}
	if err := procs.Kill(s.Sys, req.PID, req.Name); err != nil {
		fail(w, 409, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (s *Server) benchView() map[string]any {
	es := s.Bench.List()
	if es == nil {
		es = []bench.Entry{}
	}
	gs := bench.Groups(es)
	if gs == nil {
		gs = []bench.Group{}
	}
	vs := bench.Compares(gs)
	if vs == nil {
		vs = []bench.Verdict{}
	}
	return map[string]any{"entries": es, "groups": gs, "verdicts": vs}
}

func (s *Server) handleBench(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.benchView())
}

func (s *Server) handleBenchAdd(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text     string `json:"text"`
		Label    string `json:"label"`
		Baseline bool   `json:"baseline"`
	}
	if r.Method != http.MethodPost || readJSON(r, &req) != nil || len(req.Text) > 200000 {
		fail(w, 400, "petición no válida")
		return
	}
	if len(req.Label) > 60 {
		req.Label = req.Label[:60]
	}
	if _, err := s.Bench.Add(req.Text, req.Label, req.Baseline); err != nil {
		fail(w, 422, err.Error())
		return
	}
	writeJSON(w, s.benchView())
}

func (s *Server) handleBenchDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID  int  `json:"id"`
		All bool `json:"all"`
	}
	if r.Method != http.MethodPost || readJSON(r, &req) != nil {
		fail(w, 400, "petición no válida")
		return
	}
	var err error
	if req.All {
		err = s.Bench.Clear()
	} else {
		err = s.Bench.Delete(req.ID)
	}
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, s.benchView())
}

func (s *Server) handleRevertAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fail(w, 400, "petición no válida")
		return
	}
	if !s.requireAdmin(w) {
		return
	}
	results := s.Eng.RevertAll()
	for _, res := range results {
		s.logChange(res.ID, "revert", res)
	}
	writeJSON(w, results)
}
