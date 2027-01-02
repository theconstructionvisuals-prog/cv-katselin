<?php
// Yhteydenottolomake: lähettää viestin sähköpostiin, ei tallenna mitään palvelimelle.
declare(strict_types=1);
const VASTAANOTTAJA = 'info@constructionvisuals.fi';
function vastaa(bool $ok, string $v, int $k = 200): never {
  http_response_code($k);
  if (str_contains($_SERVER['HTTP_ACCEPT'] ?? '', 'application/json')) {
    header('Content-Type: application/json; charset=utf-8');
    echo json_encode(['ok' => $ok, 'viesti' => $v], JSON_UNESCAPED_UNICODE);
  } else {
    header('Content-Type: text/html; charset=utf-8');
    echo '<!doctype html><html lang="fi"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>Yhteydenotto</title><link rel="stylesheet" href="/tyyli.css"><main class="k sivu"><p class="ing">' . htmlspecialchars($v) . '</p><p><a href="/">Takaisin etusivulle</a></p></main>';
  }
  exit;
}
if (($_SERVER['REQUEST_METHOD'] ?? '') !== 'POST') { header('Location: /#yhteys', true, 303); exit; }
$lue = function (string $n, int $max, bool $rivit = false): string {
  $a = $_POST[$n] ?? '';
  if (!is_string($a) || !mb_check_encoding($a, 'UTF-8')) return '';
  $a = preg_replace($rivit ? '/[^\P{C}\n]+/u' : '/[\p{C}]+/u', ' ', str_replace("\r\n", "\n", $a)) ?? '';
  return trim(mb_substr($a, 0, $max));
};
$kiitos = 'Kiitos, viesti on lähetetty. Vastaamme sähköpostiisi.';
// roskapostin ansa: piilotettu kenttä tai liian nopea täyttö
if ($lue('verkkosivu', 50) !== '' || (isset($_POST['aika']) && (int)$_POST['aika'] < 3)) vastaa(true, $kiitos);
$nimi = $lue('nimi', 100); $sp = $lue('sahkoposti', 150); $viesti = $lue('viesti', 4000, true);
if ($nimi === '' || $viesti === '' || !filter_var($sp, FILTER_VALIDATE_EMAIL)) vastaa(false, 'Tarkista nimi, sähköpostiosoite ja viesti.', 422);
$r = ["Nimi: $nimi", "Sähköposti: $sp"];
foreach (['puhelin' => 'Puhelin', 'tyyppi' => 'Kohde', 'paikka' => 'Paikkakunta', 'rytmi' => 'Kuvausrytmi', 'tavat' => 'Dokumentointitavat'] as $k => $o) {
  $a = $lue($k, 300); if ($a !== '') $r[] = "$o: $a";
}
$ots = ['From' => 'Construction Visuals <' . VASTAANOTTAJA . '>', 'Reply-To' => $sp, 'MIME-Version' => '1.0', 'Content-Type' => 'text/plain; charset=UTF-8', 'Content-Transfer-Encoding' => 'base64'];
$ok = mail(VASTAANOTTAJA, mb_encode_mimeheader("Yhteydenotto sivustolta: $nimi", 'UTF-8', 'B'), chunk_split(base64_encode(implode("\n", $r) . "\n\n" . $viesti . "\n")), $ots, '-f' . VASTAANOTTAJA);
$ok ? vastaa(true, $kiitos) : vastaa(false, 'Lähetys ei onnistunut. Lähetä viesti osoitteeseen ' . VASTAANOTTAJA . '.', 500);
