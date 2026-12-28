package taller

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Sondas solo reales (misiones sin modo emulado): certificados, interfaces y rutas, cortafuegos.
const (
	SondaCertificado = "taller.certificado"
	SondaRed         = "taller.red"
	SondaCortafuegos = "taller.cortafuegos"
)

// certificado inspecciona un certificado X.509 y su clave (misma ruta con extensión .key).
func certificado(ctx context.Context, ej Ejecutor, ruta string) (any, error) {
	x509 := func(args ...string) (string, int, error) {
		out, code, err := ej.Run(ctx, "root", append([]string{"openssl", "x509", "-in", ruta, "-noout"}, args...)...)
		return string(out), code, err
	}
	suj, code, err := x509("-subject", "-nameopt", "RFC2253")
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, nil
	}
	emi, _, _ := x509("-issuer", "-nameopt", "RFC2253")
	sujeto := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(suj), "subject="))
	emisor := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(emi), "issuer="))
	doc := map[string]any{"sujeto": sujeto, "emisor": emisor, "autofirmado": sujeto == emisor}
	for _, parte := range strings.Split(sujeto, ",") {
		if cn, ok := strings.CutPrefix(parte, "CN="); ok {
			doc["cn"] = cn
		}
	}
	san := map[string]any{}
	if out, code, err := x509("-ext", "subjectAltName"); err == nil && code == 0 {
		lineas := strings.Split(strings.TrimSpace(out), "\n")
		if len(lineas) > 1 {
			for _, e := range strings.Split(lineas[1], ",") {
				if dns, ok := strings.CutPrefix(strings.TrimSpace(e), "DNS:"); ok {
					san[dns] = true
				}
			}
		}
	}
	doc["san"] = san
	if out, _, err := x509("-dates"); err == nil {
		var ini, fin time.Time
		for _, l := range strings.Split(out, "\n") {
			k, v, _ := strings.Cut(strings.TrimSpace(l), "=")
			t, e := time.Parse("Jan _2 15:04:05 2006 MST", strings.Join(strings.Fields(v), " "))
			if e != nil {
				t, e = time.Parse("Jan 2 15:04:05 2006 MST", strings.Join(strings.Fields(v), " "))
			}
			if e != nil {
				continue
			}
			switch k {
			case "notBefore":
				ini = t
			case "notAfter":
				fin = t
			}
		}
		if !ini.IsZero() && !fin.IsZero() {
			doc["dias"] = float64(int(fin.Sub(ini).Hours()/24 + 0.5))
		}
	}
	clave := strings.TrimSuffix(ruta, ".crt") + ".key"
	pub1, _, _ := x509("-pubkey")
	pub2, code2, _ := ej.Run(ctx, "root", "openssl", "pkey", "-in", clave, "-pubout")
	doc["clave_coincide"] = code2 == 0 && strings.TrimSpace(pub1) != "" && strings.TrimSpace(pub1) == strings.TrimSpace(string(pub2))
	return doc, nil
}

// red describe interfaces (ip -j -d addr) y rutas (ip -j route) del taller.
func red(ctx context.Context, ej Ejecutor) (any, error) {
	out, code, err := ej.Run(ctx, "root", "ip", "-j", "-d", "addr", "show")
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("ip addr terminó con %d", code)
	}
	var links []struct {
		Ifname    string   `json:"ifname"`
		Flags     []string `json:"flags"`
		Operstate string   `json:"operstate"`
		Linkinfo  struct {
			InfoKind string `json:"info_kind"`
		} `json:"linkinfo"`
		AddrInfo []struct {
			Local     string `json:"local"`
			Prefixlen int    `json:"prefixlen"`
		} `json:"addr_info"`
	}
	if err := json.Unmarshal(out, &links); err != nil {
		return nil, fmt.Errorf("ip -j addr: %v", err)
	}
	ifs := map[string]any{}
	for _, l := range links {
		dirs := map[string]any{}
		for _, a := range l.AddrInfo {
			dirs[fmt.Sprintf("%s/%d", a.Local, a.Prefixlen)] = true
		}
		up := false
		for _, f := range l.Flags {
			up = up || f == "UP"
		}
		ifs[l.Ifname] = map[string]any{"tipo": l.Linkinfo.InfoKind, "activa": up, "estado": l.Operstate, "direcciones": dirs}
	}
	rout, _, err := ej.Run(ctx, "root", "ip", "-j", "route", "show")
	if err != nil {
		return nil, err
	}
	var rs []struct {
		Dst     string `json:"dst"`
		Gateway string `json:"gateway"`
		Dev     string `json:"dev"`
	}
	_ = json.Unmarshal(rout, &rs)
	rutas := map[string]any{}
	for _, r := range rs {
		rutas[r.Dst] = map[string]any{"dev": r.Dev, "via": r.Gateway}
	}
	return map[string]any{"interfaces": ifs, "rutas": rutas}, nil
}

// cortafuegos resume `nft -s list ruleset`: tablas → cadenas → gancho, política y reglas.
func cortafuegos(ctx context.Context, ej Ejecutor) (any, error) {
	out, code, err := ej.Run(ctx, "root", "nft", "-s", "list", "ruleset")
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("nft list ruleset terminó con %d", code)
	}
	tablas := map[string]any{}
	var tabla, cadena map[string]any
	for _, l := range strings.Split(string(out), "\n") {
		l = strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(l, "table ") && strings.HasSuffix(l, "{"):
			tabla = map[string]any{}
			tablas[strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(l, "table "), "{"))] = tabla
		case strings.HasPrefix(l, "chain ") && strings.HasSuffix(l, "{") && tabla != nil:
			cadena = map[string]any{"reglas": []any{}}
			tabla[strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(l, "chain "), "{"))] = cadena
		case l == "}":
			if cadena != nil {
				cadena = nil
			} else {
				tabla = nil
			}
		case cadena != nil && strings.HasPrefix(l, "type "):
			for _, p := range strings.Split(l, ";") {
				f := strings.Fields(p)
				for i := 0; i+1 < len(f); i++ {
					switch f[i] {
					case "hook":
						cadena["gancho"] = f[i+1]
					case "policy":
						cadena["politica"] = f[i+1]
					case "type":
						cadena["tipo"] = f[i+1]
					}
				}
			}
		case cadena != nil && l != "":
			cadena["reglas"] = append(cadena["reglas"].([]any), l)
		}
	}
	return map[string]any{"tablas": tablas}, nil
}
