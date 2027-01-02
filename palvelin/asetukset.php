<?php
// TÄYTÄ NÄMÄ heittomerkkien väliin ja tallenna. Älä lähetä täytettyä tiedostoa kenellekään.
return [
    // Hetznerin alitili, jonka kansio on "projektit" ja jolla on vain lukuoikeus
    'hetzner_osoite' => '',    // esim. u123456-sub2.your-storagebox.de
    'hetzner_tunnus' => '',    // esim. u123456-sub2
    'hetzner_salasana' => '',

    // Projektit ja niiden salasanat. Yksi rivi projektia kohti.
    // Vasemmalla projektin tunnus (sama kuin kansion nimi), oikealla salasana, vähintään 12 merkkiä.
    // Kun vaihdat salasanan, kaikki aiemmin kirjautuneet joutuvat kirjautumaan uudelleen.
    'projektit' => [
        'raisionlahti' => '',
    ],

    // Projektit, joilla saa olla julkinen osa. Tyhjä = kaikki on salasanan takana.
    // Lisää projekti vasta, kun tilaaja on antanut luvan. Näkyvät osat valitaan julkaisuohjelmassa.
    'julkiset' => [
        // 'raisionlahti',
    ],

    // Asiakkaiden omat domainit. Vasemmalla domain ilman https- ja www-alkua, oikealla projektin tunnus.
    // Voi jäädä tyhjäksi. Domain pitää lisäksi liittää tähän sivustoon Hostingerissa.
    'domainit' => [
        // 'esimerkkikoulu.fi' => 'raisionlahti',
    ],
];
