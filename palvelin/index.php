<?php
// Construction Visuals – suojattu projektisivu.
// Tarkistaa salasanan ja välittää projektin tiedostot Hetzneristä. Vain lukee, ei muuta tai poista aineistoa.
declare(strict_types=1);
ini_set('display_errors', '0');

const VOIMASSA = 30 * 86400;    // kirjautuminen muistetaan 30 päivää
const JAKSO = 900;              // arvausrajoituksen jakso sekunteina
const VAARIA_OSOITE = 20;       // sallitut väärät yritykset yhdestä verkko-osoitteesta jakson aikana
const VAARIA_PROJEKTI = 200;    // ja yhteensä yhteen projektiin
const TUNNUS = '/^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$/D';
// Vain nämä tiedostot voi hakea. Kaikki muu on kiinni.
const TIEDOSTO = '~^(projekti\.json|pohjat/[a-z0-9_-]+\.(?:png|jpg|svg)|\d{4}-\d\d-\d\d/360/[a-z0-9_-]+\.jpg)$~D';
const TYYPIT = ['json' => 'application/json; charset=utf-8', 'png' => 'image/png', 'jpg' => 'image/jpeg', 'svg' => 'image/svg+xml'];

header('X-Robots-Tag: noindex, nofollow');
header('X-Content-Type-Options: nosniff');
header('Referrer-Policy: same-origin');
header('Cache-Control: private, no-store');

$kehitys = defined('CV_KEHITYS'); // vain kehittäjän omassa kokeilussa
try { $a = @include __DIR__ . '/asetukset.php'; } catch (Throwable) { $a = null; }
$juuri = rtrim(str_replace('\\', '/', dirname($_SERVER['SCRIPT_NAME'] ?? '/')), '/') . '/';
$polku = rawurldecode((string)parse_url((string)($_SERVER['REQUEST_URI'] ?? '/'), PHP_URL_PATH));
$polku = str_starts_with($polku, $juuri) ? substr($polku, strlen($juuri)) : '';
$https = in_array(strtolower((string)($_SERVER['HTTPS'] ?? '')), ['on', '1'], true) || ($_SERVER['HTTP_X_FORWARDED_PROTO'] ?? '') === 'https' || $kehitys;

function h(string $s): string { return htmlspecialchars($s, ENT_QUOTES, 'UTF-8'); }

function sivu(string $otsikko, string $sisalto, int $koodi = 200): never {
    global $juuri;
    http_response_code($koodi);
    header('Content-Type: text/html; charset=utf-8');
    header("Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; font-src 'self'; img-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'");
    echo '<!doctype html><html lang="fi"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>', h($otsikko), ' – Construction Visuals</title><link rel="icon" href="', $juuri, 'kuvake.png"><style>
@font-face{font-family:Archivo;src:url(', $juuri, 'archivo.woff2) format("woff2");font-weight:100 900;font-stretch:62% 125%;font-display:swap}
*{box-sizing:border-box}body{margin:0;min-height:100vh;background:#15171a;color:#f7f5f1;font:17px/1.5 Archivo,"Helvetica Neue",Arial,sans-serif;display:grid;align-content:center;padding:32px 20px}
main{width:100%;max-width:380px;margin:0 auto}img{display:block;width:76px;height:auto;margin-bottom:28px}
h1{font-size:32px;line-height:1.1;font-weight:600;font-stretch:112%;margin:0 0 10px}p{margin:0 0 22px;color:#d2cfc9}
label{display:block;font-weight:600;margin-bottom:7px}input{width:100%;font:inherit;color:inherit;background:#1f2226;border:1px solid #787c81;border-radius:10px;padding:13px 14px}
button{width:100%;margin-top:14px;font:inherit;font-weight:600;background:#fe5e02;color:#17110d;border:0;border-radius:10px;padding:14px;cursor:pointer}button:hover{background:#ff7a2c}
:focus-visible{outline:2px solid #ffb48a;outline-offset:2px}.virhe{color:#ffb3a7;margin:14px 0 0}</style></head><body><main><img src="', $juuri, 'logo.png" alt="Construction Visuals">', $sisalto, '</main></body></html>';
    exit;
}
function lyhyt(int $koodi): never { http_response_code($koodi); header('Content-Type: text/plain; charset=utf-8'); exit((string)$koodi); }

// ---- Asetusten tarkistus
$vika = '';
if (!is_array($a)) $vika = 'Tiedostossa asetukset.php on kirjoitusvirhe.';
elseif (!function_exists('curl_init')) $vika = 'PHP:n curl-laajennus ei ole käytössä.';
elseif (!$kehitys && !preg_match('/^u\d+(-sub\d+)?\.your-storagebox\.de$/D', trim((string)($a['hetzner_osoite'] ?? '')))) $vika = 'Hetznerin osoite puuttuu tai on väärässä muodossa.';
elseif (trim((string)($a['hetzner_tunnus'] ?? '')) === '' || (string)($a['hetzner_salasana'] ?? '') === '') $vika = 'Hetznerin tunnus tai salasana puuttuu.';
elseif (!is_array($a['projektit'] ?? null) || !$a['projektit']) $vika = 'Yhtään projektia ei ole määritelty.';
else foreach ($a['projektit'] as $t => $s) {
    if (!preg_match(TUNNUS, (string)$t) || $t === 'a') $vika = 'Projektin tunnus on väärässä muodossa. Käytä pieniä kirjaimia, numeroita ja tavuviivaa.';
    elseif (!is_string($s) || mb_strlen(trim($s)) < 12) $vika = 'Projektin salasana puuttuu tai on alle 12 merkkiä.';
}
if ($vika !== '') sivu('Sivu ei ole vielä valmis', '<h1>Sivu ei ole vielä valmis</h1><p>' . h($vika) . '</p>', 503);
if (!$https) sivu('Suojattu yhteys puuttuu', '<h1>Suojattu yhteys puuttuu</h1><p>Avaa sivu https-alkuisella osoitteella.</p>', 403);
$projektit = array_map(fn($s) => trim($s), $a['projektit']);

// ---- Kirjautumisen muistaminen: allekirjoitettu eväste, joka lakkaa toimimasta kun salasana vaihtuu
function sinetti(string $t, int $loppuu): string {
    global $a, $projektit;
    return hash_hmac('sha256', "cv1|$t|$loppuu|" . hash('sha256', $projektit[$t]), 'cv-kirjautuminen|' . $a['hetzner_salasana']);
}
function kirjautunut(string $t): bool {
    global $projektit;
    if (!isset($projektit[$t])) return false;
    $e = $_COOKIE['cv_' . $t] ?? '';
    if (!is_string($e) || !preg_match('/^(\d{10})\.([0-9a-f]{64})$/D', $e, $m)) return false;
    return (int)$m[1] > time() && hash_equals(sinetti($t, (int)$m[1]), $m[2]);
}
function evaste(string $t, string $arvo, int $loppuu): void {
    global $juuri, $kehitys;
    setcookie('cv_' . $t, $arvo, ['expires' => $loppuu, 'path' => $juuri, 'secure' => !$kehitys, 'httponly' => true, 'samesite' => 'Lax']);
}

// ---- Projektin tiedosto: /a/<projekti>/<polku>
if (preg_match('~^a/([^/]+)/(.+)$~Ds', $polku, $m)) {
    [, $t, $tiedosto] = $m;
    if (!in_array($_SERVER['REQUEST_METHOD'] ?? '', ['GET', 'HEAD'], true)) lyhyt(405);
    if (!kirjautunut($t)) lyhyt(401);
    if (!preg_match(TIEDOSTO, $tiedosto)) lyhyt(404);
    valita($t, $tiedosto);
}

function valita(string $t, string $tiedosto): never {
    global $a, $kehitys;
    @set_time_limit(300);
    while (ob_get_level()) ob_end_clean();
    $paate = pathinfo($tiedosto, PATHINFO_EXTENSION);
    $osoite = ($kehitys ? CV_KEHITYS : 'https://' . trim($a['hetzner_osoite'])) . '/' . $t . '/' . $tiedosto;
    // Hetzner sallii rajallisen määrän yhtäaikaisia yhteyksiä, joten ruuhkassa yritetään uudelleen.
    foreach ([0, 400, 1000, 2000] as $tauko) {
        if ($tauko) usleep(($tauko + random_int(0, 300)) * 1000);
        $alkoi = false; $tila = 0; $pituus = null;
        $c = curl_init($osoite);
        curl_setopt_array($c, [
            CURLOPT_USERPWD => trim($a['hetzner_tunnus']) . ':' . $a['hetzner_salasana'],
            CURLOPT_HTTPAUTH => CURLAUTH_BASIC,
            CURLOPT_CONNECTTIMEOUT => 10,
            CURLOPT_LOW_SPEED_LIMIT => 1, CURLOPT_LOW_SPEED_TIME => 60,
            CURLOPT_FOLLOWLOCATION => false,
            CURLOPT_PROTOCOLS => $kehitys ? CURLPROTO_HTTP : CURLPROTO_HTTPS,
            CURLOPT_HEADERFUNCTION => function ($c, $r) use (&$tila, &$pituus) {
                if (preg_match('~^HTTP/\S+ (\d+)~', $r, $m)) { $tila = (int)$m[1]; $pituus = null; }
                elseif (preg_match('~^content-length:\s*(\d+)~i', $r, $m)) $pituus = $m[1];
                return strlen($r);
            },
            // Tiedosto kulkee läpi pala kerrallaan, eikä sitä tallenneta Hostingerin levylle.
            CURLOPT_WRITEFUNCTION => function ($c, $pala) use (&$alkoi, &$tila, &$pituus, $paate) {
                if ($tila !== 200) return strlen($pala);
                if (!$alkoi) {
                    $alkoi = true;
                    header('Content-Type: ' . TYYPIT[$paate]);
                    header('Cache-Control: private, ' . ($paate === 'json' ? 'no-cache' : 'max-age=3600'));
                    header("Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; sandbox");
                    if ($pituus !== null) header('Content-Length: ' . $pituus);
                    header('X-Accel-Buffering: no');
                    if ($_SERVER['REQUEST_METHOD'] === 'HEAD') return 0;
                }
                echo $pala;
                flush();
                return connection_aborted() ? 0 : strlen($pala);
            },
        ]);
        curl_exec($c);
        if ($alkoi) exit;
        if ($tila === 404) lyhyt(404);
    }
    error_log('CV: Hetzner ei antanut tiedostoa, vastaus ' . $tila . ', curl ' . curl_errno($c));
    header('Retry-After: 5');
    lyhyt(502);
}

// ---- Etusivu ei paljasta projekteja
$t = rtrim($polku, '/');
if ($t === '' || $t === 'index.php') sivu('Projektisivut', '<h1>Projektisivut</h1><p>Avaa kohteesi sillä osoitteella, jonka sait Construction Visualsilta.</p>');
if (!preg_match(TUNNUS, $t)) sivu('Sivua ei löytynyt', '<h1>Sivua ei löytynyt</h1><p>Tarkista osoite.</p>', 404);
if ($polku === $t) { header('Location: ' . $juuri . $t . '/' . (($_SERVER['QUERY_STRING'] ?? '') !== '' ? '?' . $_SERVER['QUERY_STRING'] : ''), true, 301); exit; }

// ---- Kirjautuminen. Tuntematon projekti näyttää samalta kuin väärä salasana.
$virhe = '';
if (($_SERVER['REQUEST_METHOD'] ?? '') === 'POST') {
    if (isset($_POST['ulos'])) {
        evaste($t, '', 1);
        header('Location: ./', true, 303);
        exit;
    }
    $f = @fopen(__DIR__ . '/tila/yritykset.json', 'c+');
    if (!$f || !flock($f, LOCK_EX)) sivu('Kirjautuminen ei toimi', '<h1>Kirjautuminen ei toimi</h1><p>Yritä hetken kuluttua uudelleen.</p>', 503);
    $lista = json_decode((string)stream_get_contents($f), true) ?: [];
    $raja = time() - JAKSO;
    $lista = array_filter(array_map(fn($x) => array_values(array_filter((array)$x, fn($y) => $y > $raja)), $lista));
    $o = 'o' . substr(hash('sha256', $a['hetzner_salasana'] . '|' . ($_SERVER['REMOTE_ADDR'] ?? '')), 0, 24);
    $p = 'p' . $t;
    $oikein = false;
    if (count($lista[$o] ?? []) >= VAARIA_OSOITE || count($lista[$p] ?? []) >= VAARIA_PROJEKTI) {
        $virhe = 'Liian monta yritystä. Odota 15 minuuttia.';
        http_response_code(429);
    } elseif (is_string($_POST['salasana'] ?? null) && hash_equals(hash('sha256', $projektit[$t] ?? random_bytes(32)), hash('sha256', trim($_POST['salasana'])))) {
        $oikein = true;
    } else {
        $lista[$o][] = time();
        if (isset($projektit[$t])) $lista[$p][] = time();
        $virhe = 'Salasana ei täsmää. Tarkista isot ja pienet kirjaimet.';
        http_response_code(401);
    }
    ftruncate($f, 0); rewind($f); fwrite($f, (string)json_encode($lista)); fclose($f);
    if ($oikein) {
        $loppuu = time() + VOIMASSA;
        evaste($t, $loppuu . '.' . sinetti($t, $loppuu), $loppuu);
        header('Location: ' . $_SERVER['REQUEST_URI'], true, 303);
        exit;
    }
}
if (!kirjautunut($t)) sivu('Kirjaudu', '<h1>Kirjaudu kohteeseen</h1><p>Kohde näkyy vain niille, joilla on salasana.</p><form method="post"><label for="s">Salasana</label><input id="s" name="salasana" type="password" autocomplete="current-password" required autofocus' . ($virhe ? ' aria-describedby="v" aria-invalid="true"' : '') . '><button>Avaa kohde</button>' . ($virhe ? '<p class="virhe" id="v" role="alert">' . h($virhe) . '</p>' : '') . '</form>', http_response_code() ?: 200);

// ---- Katselin
header('Content-Type: text/html; charset=utf-8');
header("Content-Security-Policy: default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; font-src 'self'; img-src 'self' data: blob:; connect-src 'self'; form-action 'self'; base-uri 'self'; frame-ancestors 'none'");
$asetus = json_encode(['juuri' => $juuri . 'a/', 'projekti' => $t], JSON_HEX_TAG | JSON_HEX_AMP | JSON_UNESCAPED_SLASHES);
echo str_replace('<head>', '<head><base href="' . h($juuri) . '"><script>window.KATSELIN=' . $asetus . '</script>', (string)file_get_contents(__DIR__ . '/katselin.html'));
