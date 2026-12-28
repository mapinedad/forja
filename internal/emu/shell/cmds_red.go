package shell

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mapinedad/forja/internal/emu/vfs"
	"github.com/mapinedad/forja/internal/taller"
)

// Red emulada: el taller (172.30.0.2) en la red de Forja con el DNS interno de Docker
// (127.0.0.11) y los servicios de la misión. No hay red real: es una simulación.

// Red registra curl, dig, nslookup, ss, nc e ip.
func Red(m map[string]Comando) {
	for k, v := range map[string]Comando{"curl": cCurl, "dig": cDig, "nslookup": cNslookup, "ss": cSs, "nc": cNc, "ip": cIp} {
		m[k] = v
	}
}

// ActivarServicios configura los servicios de la misión, el DNS y los servidores lanzados con &.
func (s *Sistema) ActivarServicios(nombres []string) {
	s.servicios = map[string]taller.Servicio{}
	for _, n := range nombres {
		if sv, ok := taller.Servicios[n]; ok {
			s.servicios[sv.Alias] = sv
		}
	}
	s.DNS = func(nombre string) []string {
		nombre = strings.TrimSuffix(nombre, ".")
		for alias, sv := range s.servicios {
			if nombre == alias || nombre == sv.Contenedor {
				return []string{sv.IPEmulada}
			}
		}
		if nombre == s.Hostname || nombre == "forja-taller" {
			return []string{s.IP()}
		}
		return nil
	}
	s.Servicio = servidorNc
}

// servidorNc reconoce `nc -l [-k] [-u] [-4] [-d] [DIRECCIÓN] PUERTO` lanzado con &.
func servidorNc(args []string) (bool, []Puerto) {
	if len(args) == 0 || args[0] != "nc" {
		return false, nil
	}
	escucha, udp := false, false
	var pos []string
	for _, a := range args[1:] {
		if strings.HasPrefix(a, "-") {
			escucha = escucha || strings.ContainsRune(a, 'l')
			udp = udp || strings.ContainsRune(a, 'u')
			continue
		}
		pos = append(pos, a)
	}
	if !escucha || len(pos) == 0 || len(pos) > 2 {
		return false, nil
	}
	dir, puerto := "0.0.0.0", pos[len(pos)-1]
	if len(pos) == 2 {
		dir = pos[0]
		if dir == "localhost" {
			dir = "127.0.0.1"
		}
	}
	n, err := strconv.Atoi(puerto)
	if err != nil || n < 1 || n > 65535 {
		return false, nil
	}
	proto := "tcp"
	if udp {
		proto = "udp"
	}
	return true, []Puerto{{Proto: proto, Numero: n, Dir: dir}}
}

func (s *Sistema) resolver(host string) (string, bool) {
	if host == "localhost" || strings.HasPrefix(host, "127.") {
		return "127.0.0.1", true
	}
	data, _ := s.FS.Leer(vfs.Root, "/etc/hosts")
	for _, l := range lineas(string(data)) {
		f := strings.Fields(strings.SplitN(l, "#", 2)[0])
		for _, n := range f[min(1, len(f)):] {
			if n == host {
				return f[0], true
			}
		}
	}
	if s.DNS != nil {
		if ips := s.DNS(host); len(ips) > 0 {
			return ips[0], true
		}
	}
	if strings.Count(host, ".") == 3 && strings.Trim(host, "0123456789.") == "" {
		return host, true
	}
	return "", false
}

func (s *Sistema) servicioEn(ip string, puerto int) (taller.Servicio, bool) {
	for _, sv := range s.servicios {
		if sv.IPEmulada == ip && sv.Puerto == puerto {
			return sv, true
		}
	}
	return taller.Servicio{}, false
}

func tipoMIME(p string) string {
	switch path.Ext(p) {
	case ".html", ".htm":
		return "text/html"
	case ".json":
		return "application/json"
	case ".css":
		return "text/css"
	case ".txt":
		return "text/plain"
	}
	return "application/octet-stream"
}

const pagina404 = "<html>\r\n<head><title>404 Not Found</title></head>\r\n<body>\r\n<center><h1>404 Not Found</h1></center>\r\n<hr><center>nginx/1.30.9</center>\r\n</body>\r\n</html>\r\n"
const pagina405 = "<html>\r\n<head><title>405 Not Allowed</title></head>\r\n<body>\r\n<center><h1>405 Not Allowed</h1></center>\r\n<hr><center>nginx/1.30.9</center>\r\n</body>\r\n</html>\r\n"

// peticion simula la respuesta de nginx sirviendo archivos estáticos.
func (s *Sistema) peticion(sv taller.Servicio, metodo, ruta string) (int, []string, string) {
	ahora := s.Ahora().UTC().Format(time.RFC1123)
	ahora = strings.Replace(ahora, "UTC", "GMT", 1)
	rel := strings.TrimPrefix(ruta, "/")
	if rel == "" || strings.HasSuffix(rel, "/") {
		rel += "index.html"
	}
	cab := []string{"Server: nginx/1.30.9", "Date: " + ahora}
	contenido, ok := sv.Archivos[rel]
	switch {
	case metodo != "GET" && metodo != "HEAD":
		return 405, append(cab, "Content-Type: text/html", "Content-Length: "+strconv.Itoa(len(pagina405)), "Connection: keep-alive"), pagina405
	case !ok:
		return 404, append(cab, "Content-Type: text/html", "Content-Length: "+strconv.Itoa(len(pagina404)), "Connection: keep-alive"), pagina404
	}
	h := sha1.Sum([]byte(contenido))
	cab = append(cab, "Content-Type: "+tipoMIME(rel), "Content-Length: "+strconv.Itoa(len(contenido)),
		"Last-Modified: "+ahora, "Connection: keep-alive", `ETag: "`+hex.EncodeToString(h[:4])+`"`, "Accept-Ranges: bytes")
	return 200, cab, contenido
}

var textoEstado = map[int]string{200: "OK", 404: "Not Found", 405: "Not Allowed"}

func cCurl(c *Ctx) int {
	silencio, mostrarErr, cabeceras, incluir, fallar := false, false, false, false, false
	salida, formato, metodo := "", "", ""
	var urls []string
	args := c.Args[1:]
	for i := 0; i < len(args); i++ {
		a := args[i]
		sig := func() string {
			if i+1 < len(args) {
				i++
				return args[i]
			}
			return ""
		}
		switch {
		case a == "-o" || a == "--output":
			salida = sig()
		case a == "-O" || a == "--remote-name":
			salida = "\x00remoto"
		case a == "-w" || a == "--write-out":
			formato = sig()
		case a == "-X" || a == "--request":
			metodo = sig()
		case a == "-d" || a == "--data" || a == "-H" || a == "--header":
			if a == "-d" || a == "--data" {
				if metodo == "" {
					metodo = "POST"
				}
			}
			sig()
		case a == "-I" || a == "--head":
			cabeceras = true
		case a == "-i" || a == "--include":
			incluir = true
		case a == "-L" || a == "--location":
		case strings.HasPrefix(a, "-") && len(a) > 1 && !strings.HasPrefix(a, "--") && strings.Trim(a[1:], "sSfLiI") == "":
			silencio = silencio || strings.ContainsRune(a, 's')
			mostrarErr = mostrarErr || strings.ContainsRune(a, 'S')
			fallar = fallar || strings.ContainsRune(a, 'f')
			cabeceras = cabeceras || strings.ContainsRune(a, 'I')
			incluir = incluir || strings.ContainsRune(a, 'i')
		case a == "--silent":
			silencio = true
		case a == "--fail":
			fallar = true
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(c.Err, "curl: option %s: [emulador] no se emula (se emulan -s -S -f -I -i -o -O -w -X -L -d -H)\n", a)
			return 2
		default:
			urls = append(urls, a)
		}
	}
	if len(urls) == 0 {
		fmt.Fprintln(c.Err, "curl: no URL specified\ncurl: try 'curl --help' or 'curl --manual' for more information")
		return 2
	}
	errorCurl := func(code int, msg string) int {
		if !silencio || mostrarErr {
			fmt.Fprintf(c.Err, "curl: (%d) %s\n", code, msg)
		}
		return code
	}
	code := 0
	for _, u := range urls {
		if !strings.Contains(u, "://") {
			u = "http://" + u
		}
		pu, err := url.Parse(u)
		if err != nil || pu.Hostname() == "" {
			return errorCurl(3, "URL rejected: Malformed input to a URL function")
		}
		if pu.Scheme != "http" {
			return errorCurl(1, "[emulador] solo se emula http:// (en el taller real también funciona https)")
		}
		host := pu.Hostname()
		puerto := 80
		if p := pu.Port(); p != "" {
			puerto, _ = strconv.Atoi(p)
		}
		ip, ok := c.Sh.Sis.resolver(host)
		if !ok {
			return errorCurl(6, "Could not resolve host: "+host)
		}
		sv, ok := c.Sh.Sis.servicioEn(ip, puerto)
		if !ok {
			return errorCurl(7, fmt.Sprintf("Failed to connect to %s port %d after 0 ms: Couldn't connect to server", host, puerto))
		}
		m := metodo
		if m == "" {
			m = "GET"
			if cabeceras {
				m = "HEAD"
			}
		}
		ruta := pu.EscapedPath()
		estado, cab, cuerpo := c.Sh.Sis.peticion(sv, m, ruta)
		if fallar && estado >= 400 {
			code = errorCurl(22, fmt.Sprintf("The requested URL returned error: %d", estado))
			continue
		}
		var b strings.Builder
		if cabeceras || incluir {
			fmt.Fprintf(&b, "HTTP/1.1 %d %s\r\n", estado, textoEstado[estado])
			for _, h := range cab {
				b.WriteString(h + "\r\n")
			}
			b.WriteString("\r\n")
		}
		if m != "HEAD" {
			b.WriteString(cuerpo)
		}
		switch salida {
		case "":
			fmt.Fprint(c.Out, b.String())
		case "\x00remoto":
			nombre := path.Base(ruta)
			if nombre == "/" || nombre == "." || nombre == "" {
				return errorCurl(23, "Remote file name has no length")
			}
			if err := c.Sh.FS.Escribir(c.Sh.Cred, c.Abs(nombre), []byte(b.String()), false); err != nil {
				return errorCurl(23, "Failure writing output to destination")
			}
		default:
			if salida == "/dev/null" {
				break
			}
			if err := c.Sh.FS.Escribir(c.Sh.Cred, c.Abs(salida), []byte(b.String()), false); err != nil {
				return errorCurl(23, "Failure writing output to destination, passed "+strconv.Itoa(b.Len())+" returned 0")
			}
		}
		if formato != "" {
			tipo := ""
			for _, h := range cab {
				if v, ok := strings.CutPrefix(h, "Content-Type: "); ok {
					tipo = v
				}
			}
			r := strings.NewReplacer("%{http_code}", strconv.Itoa(estado), "%{response_code}", strconv.Itoa(estado),
				"%{content_type}", tipo, "%{size_download}", strconv.Itoa(len(cuerpo)), `\n`, "\n")
			fmt.Fprint(c.Out, r.Replace(formato))
		}
	}
	return code
}

func cDig(c *Ctx) int {
	corto := false
	var nombre string
	for _, a := range c.Args[1:] {
		switch {
		case a == "+short":
			corto = true
		case strings.HasPrefix(a, "+") || a == "A":
		case strings.HasPrefix(a, "@"):
			fmt.Fprintln(c.Err, "[emulador] solo se consulta el DNS del taller (127.0.0.11)")
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(c.Err, "Invalid option: %s\n[emulador] se emulan +short y consultas de tipo A\n", a)
			return 1
		default:
			nombre = a
		}
	}
	if nombre == "" {
		fmt.Fprintln(c.Err, "[emulador] indica un nombre: dig NOMBRE")
		return 1
	}
	var ips []string
	if c.Sh.Sis.DNS != nil {
		ips = c.Sh.Sis.DNS(nombre)
	}
	if corto {
		for _, ip := range ips {
			fmt.Fprintln(c.Out, ip)
		}
		return 0
	}
	estado := "NOERROR"
	if len(ips) == 0 {
		estado = "NXDOMAIN"
	}
	fqdn := strings.TrimSuffix(nombre, ".") + "."
	fmt.Fprintf(c.Out, "\n; <<>> DiG [emulador] <<>> %s\n;; global options: +cmd\n;; Got answer:\n;; ->>HEADER<<- opcode: QUERY, status: %s, id: 1\n\n;; QUESTION SECTION:\n;%s\t\t\tIN\tA\n", nombre, estado, fqdn)
	if len(ips) > 0 {
		fmt.Fprintln(c.Out, "\n;; ANSWER SECTION:")
		for _, ip := range ips {
			fmt.Fprintf(c.Out, "%s\t\t600\tIN\tA\t%s\n", fqdn, ip)
		}
	}
	fmt.Fprintf(c.Out, "\n;; SERVER: 127.0.0.11#53(127.0.0.11) (UDP)\n\n")
	return 0
}

func cNslookup(c *Ctx) int {
	if len(c.Args) < 2 {
		fmt.Fprintln(c.Err, "[emulador] uso: nslookup NOMBRE")
		return 1
	}
	nombre := c.Args[1]
	fmt.Fprintf(c.Out, "Server:\t\t127.0.0.11\nAddress:\t127.0.0.11#53\n\n")
	var ips []string
	if c.Sh.Sis.DNS != nil {
		ips = c.Sh.Sis.DNS(nombre)
	}
	if len(ips) == 0 {
		fmt.Fprintf(c.Out, "** server can't find %s: NXDOMAIN\n\n", nombre)
		return 1
	}
	fmt.Fprintln(c.Out, "Non-authoritative answer:")
	for _, ip := range ips {
		fmt.Fprintf(c.Out, "Name:\t%s\nAddress: %s\n", nombre, ip)
	}
	fmt.Fprintln(c.Out)
	return 0
}

func cSs(c *Ctx) int {
	tcp, udp, escucha, sinCab, proc := false, false, false, false, false
	for _, a := range c.Args[1:] {
		if !strings.HasPrefix(a, "-") || strings.HasPrefix(a, "--") {
			fmt.Fprintf(c.Err, "ss: [emulador] solo se emulan opciones cortas (-t -u -l -n -H -p): %s\n", a)
			return 1
		}
		for _, r := range a[1:] {
			switch r {
			case 't':
				tcp = true
			case 'u':
				udp = true
			case 'l':
				escucha = true
			case 'H':
				sinCab = true
			case 'p':
				proc = true
			case 'n', 'a':
			default:
				fmt.Fprintf(c.Err, "ss: [emulador] opción no emulada -%c\n", r)
				return 1
			}
		}
	}
	if !tcp && !udp {
		tcp, udp = true, true
	}
	_ = escucha
	type fila struct{ proto, estado, local, proc string }
	var filas []fila
	for _, p := range c.Sh.Sis.Procesos() {
		for _, pt := range p.Puertos {
			if (pt.Proto == "tcp" && !tcp) || (pt.Proto == "udp" && !udp) {
				continue
			}
			est := "LISTEN"
			if pt.Proto == "udp" {
				est = "UNCONN"
			}
			pr := ""
			if proc && (c.Sh.Cred.UID == 0 || p.Usuario == c.Sh.Usuario) {
				pr = fmt.Sprintf(`users:(("nc",pid=%d,fd=3))`, p.PID)
			}
			filas = append(filas, fila{pt.Proto, est, fmt.Sprintf("%s:%d", pt.Dir, pt.Numero), pr})
		}
	}
	sort.Slice(filas, func(i, j int) bool { return filas[i].proto+filas[i].local < filas[j].proto+filas[j].local })
	if !sinCab {
		fmt.Fprintf(c.Out, "%-6s %-7s %-6s %-6s %-20s %-20s %s\n", "Netid", "State", "Recv-Q", "Send-Q", "Local Address:Port", "Peer Address:Port", "Process")
	}
	for _, f := range filas {
		fmt.Fprintf(c.Out, "%-6s %-7s %-6s %-6s %-20s %-20s %s\n", f.proto, f.estado, "0", "1", f.local, "0.0.0.0:*", f.proc)
	}
	return 0
}

func cNc(c *Ctx) int {
	if vivo, _ := servidorNc(c.Args); vivo {
		if c.Bg {
			return 0
		}
		c.Errf("[emulador] un servidor en primer plano bloquearía la terminal: añade & al final (nc ... &)")
		return 1
	}
	var pos []string
	escaneo := false
	for _, a := range c.Args[1:] {
		if strings.HasPrefix(a, "-") {
			escaneo = escaneo || strings.ContainsRune(a, 'z')
			continue
		}
		pos = append(pos, a)
	}
	if len(pos) != 2 {
		fmt.Fprintln(c.Err, "usage: nc [-46CDdFhklNnrStUuvZz] [destination] [port]")
		return 1
	}
	ip, ok := c.Sh.Sis.resolver(pos[0])
	puerto, _ := strconv.Atoi(pos[1])
	if !ok {
		fmt.Fprintf(c.Err, "nc: getaddrinfo for host \"%s\" port %s: Name or service not known\n", pos[0], pos[1])
		return 1
	}
	if _, ok := c.Sh.Sis.servicioEn(ip, puerto); ok {
		return 0
	}
	for _, pt := range c.Sh.Sis.Puertos() {
		if pt.Numero == puerto && (ip == "127.0.0.1" || pt.Dir == "0.0.0.0" || pt.Dir == ip) {
			return 0
		}
	}
	if !escaneo {
		fmt.Fprintf(c.Err, "nc: connect to %s port %d (tcp) failed: Connection refused\n", pos[0], puerto)
	}
	return 1
}

func cIp(c *Ctx) int {
	args := c.Args[1:]
	if len(args) > 0 && (args[0] == "-br" || args[0] == "-4") {
		args = args[1:]
	}
	if len(args) == 0 {
		fmt.Fprintln(c.Err, "Usage: ip [ OPTIONS ] OBJECT { COMMAND | help }")
		return 255
	}
	switch args[0] {
	case "a", "addr", "address":
		fmt.Fprintf(c.Out, "1: lo: <LOOPBACK,UP,LOWER_UP> mtu 65536 qdisc noqueue state UNKNOWN group default qlen 1000\n    link/loopback 00:00:00:00:00:00 brd 00:00:00:00:00:00\n    inet 127.0.0.1/8 scope host lo\n       valid_lft forever preferred_lft forever\n2: eth0@if7: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc noqueue state UP group default\n    link/ether 02:42:ac:1e:00:02 brd ff:ff:ff:ff:ff:ff link-netnsid 0\n    inet %s/16 brd 172.30.255.255 scope global eth0\n       valid_lft forever preferred_lft forever\n", c.Sh.Sis.IP())
		return 0
	case "r", "route":
		fmt.Fprintln(c.Out, "default via 172.30.0.1 dev eth0 \n172.30.0.0/16 dev eth0 proto kernel scope link src 172.30.0.2 ")
		return 0
	}
	fmt.Fprintf(c.Err, "[emulador] en modo emulado solo se emulan `ip addr` e `ip route`; el resto, en el taller real\n")
	return 1
}
