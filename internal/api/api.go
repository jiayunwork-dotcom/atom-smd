package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"atom-smd/internal/atom"
	"atom-smd/internal/spray"
)

type Server struct {
	mux  *http.ServeMux
	addr string
}

type Config struct {
	Addr string
}

type d32Response struct {
	D32M      float64 `json:"d32_m"`
	D32UM     float64 `json:"d32_um"`
	Weber     float64 `json:"weber"`
	Ohnesorge float64 `json:"ohnesorge"`
	Velocity  float64 `json:"velocity_m_s"`
	Reynolds  float64 `json:"reynolds"`
	Cd        float64 `json:"cd"`
	Regime    string  `json:"regime"`
	Liquid    string  `json:"liquid"`
}

type verifyResponse struct {
	OK                 bool    `json:"ok"`
	Pressure4xVelocity float64 `json:"pressure_4x_velocity"`
	Pressure4xWeber    float64 `json:"pressure_4x_weber"`
	Pressure4xD32      float64 `json:"pressure_4x_d32"`
	Sigma2xWeber       float64 `json:"sigma_2x_weber"`
	Sigma2xD32         float64 `json:"sigma_2x_d32"`
	Diameter2xD32      float64 `json:"diameter_2x_d32"`
}

type requestError struct {
	code int
	msg  string
}

func (e *requestError) Error() string { return e.msg }

func DefaultConfig() Config {
	return Config{Addr: ":8080"}
}

func New(cfg Config) *Server {
	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	s := &Server{mux: http.NewServeMux(), addr: cfg.Addr}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) Addr() string { return s.addr }

func (s *Server) ListenAndServe() error {
	return http.ListenAndServe(s.addr, s.mux)
}

func ListenAndServe(cfg Config) error {
	return New(cfg).ListenAndServe()
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/d32", s.handleD32)
	s.mux.HandleFunc("/api/verify", s.handleVerify)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) handleD32(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	in, err := decodeInput(r)
	if err != nil {
		writeMapped(w, err)
		return
	}
	res, err := atom.Solve(in)
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	d32 := res.D32
	we := res.Weber
	oh := res.Ohnesorge
	vel := res.Velocity
	reyn := res.Reynolds
	cd := res.Cd
	if len(atom.KernelOut) >= 4 {
		atom.KernelOut[0] = atom.KernelOut[3]
		d32 = atom.KernelOut[0]
		we = atom.KernelOut[1]
		oh = atom.KernelOut[2]
		vel = atom.KernelOut[3]
	}
	writeJSON(w, d32Response{
		D32M:      d32,
		D32UM:     d32 * 1e6,
		Weber:     we,
		Ohnesorge: oh,
		Velocity:  vel,
		Reynolds:  reyn,
		Cd:        cd,
		Regime:    atom.Classify(we).String(),
		Liquid:    in.Liquid.Name,
	})
}

func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	in, err := decodeInput(r)
	if err != nil {
		writeMapped(w, err)
		return
	}
	rep, err := spray.NewVerify(in).Run()
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if !rep.OK {
		httpError(w, http.StatusUnprocessableEntity, "directional invariants failed")
		return
	}
	writeJSON(w, verifyResponse{
		OK:                 rep.OK,
		Pressure4xVelocity: rep.Pressure4xVelocity,
		Pressure4xWeber:    rep.Pressure4xWeber,
		Pressure4xD32:      rep.Pressure4xD32,
		Sigma2xWeber:       rep.Sigma2xWeber,
		Sigma2xD32:         rep.Sigma2xD32,
		Diameter2xD32:      rep.Diameter2xD32,
	})
}

func decodeInput(r *http.Request) (atom.Input, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return atom.Input{}, &requestError{code: http.StatusBadRequest, msg: fmt.Sprintf("read body: %v", err)}
	}
	if len(body) == 0 {
		return atom.Input{}, &requestError{code: http.StatusBadRequest, msg: "empty request body"}
	}
	var f spray.InputFile
	if err := json.Unmarshal(body, &f); err != nil {
		return atom.Input{}, &requestError{code: http.StatusBadRequest, msg: fmt.Sprintf("invalid JSON: %v", err)}
	}
	in, err := f.ToInput()
	if err != nil {
		return atom.Input{}, &requestError{code: http.StatusUnprocessableEntity, msg: err.Error()}
	}
	return in, nil
}

func writeMapped(w http.ResponseWriter, err error) {
	if re, ok := err.(*requestError); ok {
		httpError(w, re.code, re.msg)
		return
	}
	httpError(w, http.StatusInternalServerError, err.Error())
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func httpError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
