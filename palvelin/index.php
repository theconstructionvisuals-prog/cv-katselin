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
// katselu/ = sivuston omat kevyet versiot, aineisto/ = asiakkaan ladattavat tiedostot.
const KATSELU = '~^katselu/(?:projekti\.json|julkinen\.json|(?:kuvat|pano|sisa|pohjat|video)/[A-Za-z0-9_-]+\.(?:jpg|png|svg|mp4)|tiilet/[0-9-]{10}/(?:esi\.jpg|\d/[bdflru]/\d{1,3}/\d{1,3}\.jpg))$~D';
const AINEISTO = '~^aineisto(?:/[\p{L}\p{N}][\p{L}\p{N} ._()-]{0,120}){1,5}\.(?:jpe?g|png|svg|pdf|mp4|mov|glb|obj|zip)$~Diu';
const TYYPIT = ['json' => 'application/json; charset=utf-8', 'png' => 'image/png', 'jpg' => 'image/jpeg', 'jpeg' => 'image/jpeg', 'svg' => 'image/svg+xml', 'mp4' => 'video/mp4', 'mov' => 'video/quicktime', 'pdf' => 'application/pdf'];
const PALA = 4194304;           // video annetaan enintään 4 Mt:n paloina, jotta Hetznerin yhteydet vapautuvat nopeasti
const ZIP_KOKO = 1000000000;    // zip-paketin yläraja
const ZIP_KPL = 500;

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
// Asiakkaan oma domain avaa suoraan hänen projektinsa: 'domainit' => ['osoite.fi' => 'projektin tunnus']
$domainit = [];
if ($vika === '' && isset($a['domainit'])) {
    if (!is_array($a['domainit'])) $vika = 'Kohta domainit on väärässä muodossa.';
    else foreach ($a['domainit'] as $d => $t) {
        if (!is_string($d) || !preg_match('/^(?!www\.)[a-z0-9-]+(\.[a-z0-9-]+)+$/D', $d)) $vika = 'Domain on väärässä muodossa. Kirjoita se pienillä kirjaimilla ilman https- ja www-alkua.';
        elseif (!is_string($t) || !isset($a['projektit'][$t])) $vika = 'Domainille merkittyä projektia ei ole projektien luettelossa.';
        else $domainit[$d] = $t;
    }
}
if ($vika !== '') sivu('Sivu ei ole vielä valmis', '<h1>Sivu ei ole vielä valmis</h1><p>' . h($vika) . '</p>', 503);
if (!$https) sivu('Suojattu yhteys puuttuu', '<h1>Suojattu yhteys puuttuu</h1><p>Avaa sivu https-alkuisella osoitteella.</p>', 403);
$projektit = array_map(fn($s) => trim($s), $a['projektit']);
$isanta = preg_replace('/:\d+$/D', '', strtolower((string)($_SERVER['HTTP_HOST'] ?? '')));
$paljas = str_starts_with($isanta, 'www.') ? substr($isanta, 4) : $isanta;
$oma = $domainit[$paljas] ?? null;   // projekti, jos sivu avattiin asiakkaan omalla domainilla
$kysely = ($_SERVER['QUERY_STRING'] ?? '') !== '' && !isset($_GET['kirjaudu']) ? '?' . $_SERVER['QUERY_STRING'] : '';
if ($oma !== null && $isanta !== $paljas) { header('Location: https://' . $paljas . $juuri . $kysely, true, 302); exit; }

if (isset($a['julkiset']) && !is_array($a['julkiset'])) sivu('Sivu ei ole vielä valmis', '<h1>Sivu ei ole vielä valmis</h1><p>Kohta julkiset on väärässä muodossa.</p>', 503);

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

// ---- Julkinen osa. Auki vain, jos projekti on asetuksissa kohdassa 'julkiset' JA julkaisuohjelma on lähettänyt tiedoston julkinen.json.
// Tiedostossa on luettelo niistä kuvista ja videoista, jotka saa nähdä ilman salasanaa. Epäselvässä tilanteessa kaikki on kiinni.
const JULKINEN = '~^katselu/(?:(?:kuvat|video)/[A-Za-z0-9_-]+\.(?:jpg|mp4)|tiilet/[0-9-]{10}/(?:esi\.jpg|\d/[bdflru]/\d{1,3}/\d{1,3}\.jpg))$~D';
function julkinen(string $t): ?array {
    global $a, $projektit;
    static $muisti = [];
    if (array_key_exists($t, $muisti)) return $muisti[$t];
    $muisti[$t] = null;
    if (!isset($projektit[$t]) || !is_array($a['julkiset'] ?? null) || !in_array($t, $a['julkiset'], true)) return null;
    $v = __DIR__ . '/tila/julkinen-' . $t . '.json';
    $s = @filemtime($v) > time() - 60 ? (string)@file_get_contents($v) : null;
    if ($s === null) {
        $s = '';
        [$tila, $ok] = hae($t, 'katselu/julkinen.json', [], fn() => true, function (string $o) use (&$s) { $s .= $o; return strlen($s) < 4000000; });
        if (!$ok || $tila !== 200) $s = '';
        $u = $v . '.' . bin2hex(random_bytes(4));
        if (@file_put_contents($u, $s) !== false) @rename($u, $v);
    }
    $d = json_decode($s, true);
    if (!is_array($d) || !is_array($d['julkiset'] ?? null) || empty($d['kerrat'])) return null;
    return $muisti[$t] = ['json' => $s, 'luettelo' => array_fill_keys(array_filter($d['julkiset'], 'is_string'), true)];
}
function saaNahda(string $t, string $tiedosto): bool {
    if (!preg_match(JULKINEN, $tiedosto) || !($j = julkinen($t))) return false;
    $f = substr($tiedosto, strlen('katselu/'));
    return isset($j['luettelo'][str_starts_with($f, 'tiilet/') ? substr($f, 0, 17) : $f]);
}

// ---- Projektin tiedosto: /a/<projekti>/<polku>
if (preg_match('~^a/([^/]+)/(.+)$~Ds', $polku, $m)) {
    [, $t, $tiedosto] = $m;
    if ($oma !== null && $t !== $oma) lyhyt(404);
    $tapa = $_SERVER['REQUEST_METHOD'] ?? '';
    if ($tiedosto === 'zip') {
        if ($tapa !== 'POST') lyhyt(405);
        if (!kirjautunut($t)) lyhyt(401);
        zippaa($t, $_POST['tiedostot'] ?? null);
    }
    if (!in_array($tapa, ['GET', 'HEAD'], true)) lyhyt(405);
    if ($tiedosto === 'katselu/julkinen.json') {
        if (!($j = julkinen($t))) lyhyt(kirjautunut($t) ? 404 : 401);
        header('Content-Type: application/json; charset=utf-8');
        header('Cache-Control: private, no-cache');
        exit($tapa === 'HEAD' ? '' : $j['json']);
    }
    if (!kirjautunut($t) && !saaNahda($t, $tiedosto)) lyhyt(401);
    if (!preg_match(KATSELU, $tiedosto) && !preg_match(AINEISTO, $tiedosto)) lyhyt(404);
    valita($t, $tiedosto);
}

// Hakee tiedoston Hetzneristä pala kerrallaan. $alku saa vastauksen tilan ja otsikot, $pala sisällön. Levylle ei tallenneta mitään.
function hae(string $t, string $tiedosto, array $otsikot, callable $alku, callable $pala): array {
    global $a, $kehitys;
    $osoite = ($kehitys ? CV_KEHITYS : 'https://' . trim($a['hetzner_osoite'])) . '/' . implode('/', array_map('rawurlencode', explode('/', $t . '/' . $tiedosto)));
    $tila = 0;
    // Hetzner sallii rajallisen määrän yhtäaikaisia yhteyksiä, joten ruuhkassa yritetään uudelleen.
    foreach ([0, 400, 1000, 2000] as $tauko) {
        if ($tauko) usleep(($tauko + random_int(0, 300)) * 1000);
        $alkoi = false; $tila = 0; $saatu = [];
        $c = curl_init($osoite);
        curl_setopt_array($c, [
            CURLOPT_USERPWD => trim($a['hetzner_tunnus']) . ':' . $a['hetzner_salasana'],
            CURLOPT_HTTPAUTH => CURLAUTH_BASIC,
            CURLOPT_HTTPHEADER => $otsikot,
            CURLOPT_CONNECTTIMEOUT => 10,
            CURLOPT_LOW_SPEED_LIMIT => 1, CURLOPT_LOW_SPEED_TIME => 60,
            CURLOPT_FOLLOWLOCATION => false,
            CURLOPT_PROTOCOLS => $kehitys ? CURLPROTO_HTTP : CURLPROTO_HTTPS,
            CURLOPT_HEADERFUNCTION => function ($c, $r) use (&$tila, &$saatu) {
                if (preg_match('~^HTTP/\S+ (\d+)~', $r, $m)) { $tila = (int)$m[1]; $saatu = []; }
                elseif (preg_match('~^(content-length|content-range|etag|last-modified):\s*([\x20-\x7e]+?)\s*$~i', $r, $m)) $saatu[strtolower($m[1])] = $m[2];
                return strlen($r);
            },
            CURLOPT_WRITEFUNCTION => function ($c, $osa) use (&$alkoi, &$tila, &$saatu, $alku, $pala) {
                if ($tila !== 200 && $tila !== 206) return strlen($osa);
                if (!$alkoi) { $alkoi = true; if ($alku($tila, $saatu) === false) return 0; }
                return $pala($osa) === false ? 0 : strlen($osa);
            },
        ]);
        $ok = curl_exec($c);
        if ($alkoi) return [$tila, $ok !== false];
        if ($tila === 404 || $tila === 416) return [$tila, false];
    }
    error_log('CV: Hetzner ei antanut tiedostoa, vastaus ' . $tila . ', curl ' . curl_errno($c));
    return [502, false];
}
function valmistele(): void { @set_time_limit(0); @ini_set('zlib.output_compression', '0'); while (ob_get_level()) ob_end_clean(); }

function valita(string $t, string $tiedosto): never {
    valmistele();
    $paate = strtolower(pathinfo($tiedosto, PATHINFO_EXTENSION));
    $katselu = str_starts_with($tiedosto, 'katselu/');
    $otsikot = [];
    $vali = (string)($_SERVER['HTTP_RANGE'] ?? '');
    if (preg_match('/^bytes=(\d{0,15})-(\d{0,15})$/D', $vali, $m) && $m[1] . $m[2] !== '') {
        if ($katselu && $paate === 'mp4' && $m[1] !== '') $m[2] = (string)min($m[2] === '' ? PHP_INT_MAX : (int)$m[2], (int)$m[1] + PALA - 1);
        $otsikot[] = 'Range: bytes=' . $m[1] . '-' . $m[2];
        $jos = (string)($_SERVER['HTTP_IF_RANGE'] ?? '');
        if (preg_match('/^[\x20-\x7e]{1,200}$/D', $jos)) $otsikot[] = 'If-Range: ' . $jos;
    }
    [$tila] = hae($t, $tiedosto, $otsikot, function (int $tila, array $o) use ($paate, $katselu, $tiedosto) {
        http_response_code($tila);
        header('Content-Type: ' . (TYYPIT[$paate] ?? 'application/octet-stream'));
        header('Cache-Control: private, ' . ($paate === 'json' ? 'no-cache' : 'max-age=3600'));
        header("Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; sandbox");
        header('Accept-Ranges: bytes');
        header('X-Accel-Buffering: no');
        foreach (['content-length' => 'Content-Length', 'content-range' => 'Content-Range', 'etag' => 'ETag', 'last-modified' => 'Last-Modified'] as $k => $n) if (isset($o[$k])) header($n . ': ' . $o[$k]);
        if (!$katselu) liite(basename($tiedosto));
        return $_SERVER['REQUEST_METHOD'] !== 'HEAD';
    }, function (string $osa) { echo $osa; flush(); return !connection_aborted(); });
    if ($tila === 200 || $tila === 206) exit;
    if ($tila === 502) header('Retry-After: 5');
    lyhyt($tila);
}
function liite(string $nimi): void {
    header('Content-Disposition: attachment; filename="' . preg_replace('/[^A-Za-z0-9 ._()-]/', '_', $nimi) . "\"; filename*=UTF-8''" . rawurlencode($nimi));
}

// Kokoaa zip-paketin lennossa. Koot ja tarkistussummat tulevat projektin tiedoista, joten paketin koko tiedetään heti alussa.
function zippaa(string $t, mixed $pyynto): never {
    valmistele();
    $json = '';
    [$tila, $ok] = hae($t, 'katselu/projekti.json', [], fn() => true, function (string $o) use (&$json) { $json .= $o; return strlen($json) < 8000000; });
    $luettelo = $ok && $tila === 200 ? array_column(json_decode($json, true)['tiedostot']['tiedostot'] ?? [], null, 'lataus') : [];
    $halutut = is_string($pyynto) && strlen($pyynto) < 200000 ? json_decode($pyynto, true) : null;
    if (!$luettelo) lyhyt(502);
    if (!is_array($halutut) || !$halutut || count($halutut) > ZIP_KPL) lyhyt(400);
    $lista = []; $koko = 22; $sisalto = 0;
    foreach ($halutut as $l) {
        $f = is_string($l) ? ($luettelo[$l] ?? null) : null;
        if (!$f || !preg_match(AINEISTO, $l) || !is_int($f['koko'] ?? null) || !is_int($f['crc'] ?? null)) lyhyt(400);
        if (isset($lista[$l])) continue;
        $nimi = substr($l, strlen('aineisto/'));
        $lista[$l] = ['nimi' => $nimi, 'koko' => $f['koko'], 'crc' => $f['crc']];
        $koko += 76 + 2 * strlen($nimi) + $f['koko']; $sisalto += $f['koko'];
    }
    if ($sisalto > ZIP_KOKO) lyhyt(413);
    header('Content-Type: application/zip');
    header('Content-Length: ' . $koko);
    header('Cache-Control: private, no-store');
    header('X-Accel-Buffering: no');
    liite($t . '_' . date('Y-m-d') . '.zip');
    $paiva = ((int)date('Y') - 1980) << 9 | (int)date('n') << 5 | (int)date('j'); $kello = (int)date('G') << 11 | (int)date('i') << 5;
    $hakemisto = ''; $kohta = 0;
    foreach ($lista as $l => $f) {
        $yhteiset = pack('vvvvvVVVvv', 20, 0x0800, 0, $kello, $paiva, $f['crc'], $f['koko'], $f['koko'], strlen($f['nimi']), 0);
        echo "PK\x03\x04", $yhteiset, $f['nimi'];
        $tullut = 0;
        [$tila, $ok] = hae($t, $l, [], fn(int $tila, array $o) => $tila === 200 && (int)($o['content-length'] ?? -1) === $f['koko'], function (string $osa) use (&$tullut) { $tullut += strlen($osa); echo $osa; flush(); return !connection_aborted(); });
        // Vajaa paketti katkaistaan, jolloin selain ilmoittaa latauksen epäonnistuneen.
        if (!$ok || $tullut !== $f['koko']) { error_log('CV: zip keskeytyi, tiedosto ' . $l); exit; }
        $hakemisto .= "PK\x01\x02" . pack('v', 20) . $yhteiset . pack('vvvVV', 0, 0, 0, 0, $kohta) . $f['nimi'];
        $kohta += 30 + strlen($f['nimi']) + $f['koko'];
    }
    echo $hakemisto, "PK\x05\x06", pack('vvvvVVv', 0, 0, count($lista), count($lista), strlen($hakemisto), $kohta, 0);
    exit;
}

// ---- Etusivu ei paljasta projekteja
$t = rtrim($polku, '/');
if ($oma !== null) {
    if ($t === $oma) { header('Location: ' . $juuri . $kysely, true, 302); exit; }
    if ($t !== '' && $t !== 'index.php') sivu('Sivua ei löytynyt', '<h1>Sivua ei löytynyt</h1><p>Tarkista osoite.</p>', 404);
    $t = $oma;
} elseif ($t === '' || $t === 'index.php') sivu('Projektisivut', '<h1>Projektisivut</h1><p>Avaa kohteesi sillä osoitteella, jonka sait Construction Visualsilta.</p>');
if (!preg_match(TUNNUS, $t)) sivu('Sivua ei löytynyt', '<h1>Sivua ei löytynyt</h1><p>Tarkista osoite.</p>', 404);
if ($oma === null && $polku === $t) { header('Location: ' . $juuri . $t . '/' . (($_SERVER['QUERY_STRING'] ?? '') !== '' ? '?' . $_SERVER['QUERY_STRING'] : ''), true, 301); exit; }

// ---- Kirjautuminen. Tuntematon projekti näyttää samalta kuin väärä salasana.
$virhe = '';
if (($_SERVER['REQUEST_METHOD'] ?? '') === 'POST') {
    if (isset($_POST['ulos'])) {
        evaste($t, '', 1);
        header('Location: ' . $juuri . ($oma === null ? $t . '/' : ''), true, 303);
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
        header('Location: ' . $juuri . ($oma === null ? $t . '/' : '') . $kysely, true, 303);
        exit;
    }
}
$julkisena = !kirjautunut($t) && ($_SERVER['REQUEST_METHOD'] ?? '') !== 'POST' && !isset($_GET['kirjaudu']) && julkinen($t) !== null;
if (!kirjautunut($t) && !$julkisena) sivu('Kirjaudu', '<h1>Kirjaudu kohteeseen</h1><p>Kohde näkyy vain niille, joilla on salasana.</p><form method="post"><label for="s">Salasana</label><input id="s" name="salasana" type="password" autocomplete="current-password" required autofocus' . ($virhe ? ' aria-describedby="v" aria-invalid="true"' : '') . '><button>Avaa kohde</button>' . ($virhe ? '<p class="virhe" id="v" role="alert">' . h($virhe) . '</p>' : '') . '</form>' . (julkinen($t) ? '<p style="margin-top:22px"><a href="' . h($juuri . ($oma === null ? $t . '/' : '')) . '" style="color:#ffb48a">Katso julkinen sivu</a></p>' : ''), http_response_code() ?: 200);

// ---- Projektisivu
header('Content-Type: text/html; charset=utf-8');
header("Content-Security-Policy: default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; font-src 'self'; img-src 'self' data: blob:; media-src 'self'; connect-src 'self'; frame-src https://www.youtube-nocookie.com; form-action 'self'; base-uri 'none'; frame-ancestors 'none'");
$js = fn(string $x) => json_encode($x, JSON_HEX_TAG | JSON_HEX_AMP | JSON_UNESCAPED_SLASHES);
$omat = '<link rel="icon" href="' . h($juuri) . 'kuvake.png"><script>window.PROJEKTI_JUURI=' . $js($juuri . 'a/' . $t . '/katselu/') . ';window.PROJEKTI_LATAUS=' . $js($juuri . 'a/' . $t . '/') . ($julkisena ? ';window.PROJEKTI_JULKINEN=true' : '') . '</script>';
echo strtr((string)file_get_contents(__DIR__ . '/sivu.html'), [
    '<title>Projektisivun malli</title>' => '<title>Construction Visuals</title>' . $omat,
    'src="logo.png"' => 'src="' . h($juuri) . 'logo.png"',
    'src="marzipano.js"' => 'src="' . h($juuri) . 'marzipano.js"',
    'url(archivo.woff2)' => 'url(' . h($juuri) . 'archivo.woff2)',
]);
