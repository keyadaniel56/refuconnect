const RC_I18N = {
  en: {
    nav_pillars:"Pillars", nav_how:"How it works", nav_impact:"Impact", nav_get_started:"Get Started", nav_dashboard:"Dashboard",
    hero_badge:"Built for low-bandwidth environments",
    hero_title_a:"One trusted digital gateway for ", hero_title_b:"verified support", hero_title_c:" and ", hero_title_d:"decent work", hero_title_e:".",
    hero_sub:"RefuConnect helps refugees and host communities in Kakuma and Kalobeyei find verified services, real opportunities, and safe support — without scams, hidden fees, or confusing systems.",
    cta_profile:"Create your profile", cta_explore:"Explore how it works", cta_browse:"Browse services",
    footer:"Connecting refugees to verified services, opportunities, and support.",
    services:"Services", opportunities:"Opportunities", education:"Education", community:"Community",
    welcome:"Welcome to RefuConnect", signin:"Sign in", register:"Complete Setup & Explore Opportunities"
  },
  sw: {
    nav_pillars:"Nguzo", nav_how:"Jinsi inavyofanya kazi", nav_impact:"Athari", nav_get_started:"Anza", nav_dashboard:"Dashibodi",
    hero_badge:"Imejengwa kwa mazingira ya mtandao hafifu",
    hero_title_a:"Lango moja linaloaminika la kidijitali kwa ", hero_title_b:"msaada uliothibitishwa", hero_title_c:" na ", hero_title_d:"kazi zenye heshima", hero_title_e:".",
    hero_sub:"RefuConnect husaidia wakimbizi na jamii mwenyeji Kakuma na Kalobeyei kupata huduma zilizothibitishwa, fursa halisi, na msaada salama — bila ulaghai, ada zilizofichwa, au mifumo ngumu.",
    cta_profile:"Tengeneza wasifu wako", cta_explore:"Gundua jinsi inavyofanya kazi", cta_browse:"Vinjari huduma",
    footer:"Kuunganisha wakimbizi na huduma, fursa, na msaada uliothibitishwa.",
    services:"Huduma", opportunities:"Fursa", education:"Elimu", community:"Jamii",
    welcome:"Karibu RefuConnect", signin:"Ingia", register:"Kamilisha Usanidi na Chunguza Fursa"
  },
  so: {
    nav_pillars:"Tiirarka", nav_how:"Sida ay u shaqeyso", nav_impact:"Saamaynta", nav_get_started:"Bilow", nav_dashboard:"Dashboard",
    hero_badge:"Waxaa loo dhisay deegaan internet gaabis ah",
    hero_title_a:"Hal marin digital oo la aamini karo oo loogu talagalay ", hero_title_b:"taageero la xaqiijiyay", hero_title_c:" iyo ", hero_title_d:"shaqo sharaf leh", hero_title_e:".",
    hero_sub:"RefuConnect waxay ka caawisaa qaxootiga iyo bulshada martida loo yahay ee Kakuma iyo Kalobeyei inay helaan adeegyo la xaqiijiyay, fursado dhab ah, iyo taageero ammaan ah.",
    cta_profile:"Samee profile-kaaga", cta_explore:"Baro sida ay u shaqeyso", cta_browse:"Baadh adeegyada",
    footer:"Isku xirka qaxootiga adeegyo, fursado, iyo taageero la xaqiijiyay.",
    services:"Adeegyo", opportunities:"Fursado", education:"Waxbarasho", community:"Bulsho",
    welcome:"Ku soo dhawoow RefuConnect", signin:"Gal", register:"Dhammaystir dejinta oo sahaminta fursadaha"
  },
  om: {
    nav_pillars:"Utubaawwan", nav_how:"Akka hojjetu", nav_impact:"Dhiibbaa", nav_get_started:"Jalqabi", nav_dashboard:"Daashboordii",
    hero_badge:"Naannoo interneetii dadhabaa'f ijaarame",
    hero_title_a:"Karra dijitaalaa amanamaa tokko ", hero_title_b:"deeggarsa mirkanaa'eef", hero_title_c:" fi ", hero_title_d:"hojii kabajamaa", hero_title_e:".",
    hero_sub:"RefuConnect baqattootaa fi hawaasa keessummeessaa Kakuma fi Kalobeyei tajaajila mirkanaa'e, carraa dhugaa, fi deeggarsa nageenya qabu argachuuf gargaara.",
    cta_profile:"Piroofaayila kee uumi", cta_explore:"Akka hojjetu ilaali", cta_browse:"Tajaajiloota sakatta'i",
    footer:"Baqattoota tajaajila, carraa fi deeggarsa mirkanaa'e waliin walqabsiisuu.",
    services:"Tajaajiloota", opportunities:"Carraa", education:"Barnoota", community:"Hawaasa",
    welcome:"Baga nagaan dhuftan RefuConnect", signin:"Seeni", register:"Qopheessaa xumuriitii carraa ilaali"
  },
  ar: {
    nav_pillars:"الركائز", nav_how:"كيف يعمل", nav_impact:"الأثر", nav_get_started:"ابدأ", nav_dashboard:"لوحة التحكم",
    hero_badge:"مصمم لبيئات الإنترنت منخفضة السرعة",
    hero_title_a:"بوابة رقمية موثوقة واحدة لـ ", hero_title_b:"الدعم الموثق", hero_title_c:" و ", hero_title_d:"العمل اللائق", hero_title_e:".",
    hero_sub:"يساعد RefuConnect اللاجئين والمجتمعات المضيفة في كاكوما وكالوبيي على العثور على خدمات موثقة وفرص حقيقية ودعم آمن — دون احتيال أو رسوم خفية.",
    cta_profile:"أنشئ ملفك الشخصي", cta_explore:"اكتشف كيف يعمل", cta_browse:"تصفح الخدمات",
    footer:"ربط اللاجئين بالخدمات والفرص والدعم الموثق.",
    services:"الخدمات", opportunities:"الفرص", education:"التعليم", community:"المجتمع",
    welcome:"مرحبًا بك في RefuConnect", signin:"تسجيل الدخول", register:"أكمل الإعداد واستكشف الفرص"
  }
};

function rcLang() { return localStorage.getItem('rc_lang') || (RC.user()?.preferred_language) || 'en'; }
function rcSetLang(lang) { localStorage.setItem('rc_lang', lang); rcApplyI18n(lang); }
function rcT(key) { const l=rcLang(); return (RC_I18N[l]&&RC_I18N[l][key]) || RC_I18N.en[key] || key; }

function rcApplyI18n(lang) {
  const dict = RC_I18N[lang] || RC_I18N.en;
  document.documentElement.lang = lang === 'ar' ? 'ar' : lang;
  document.documentElement.dir = lang === 'ar' ? 'rtl' : 'ltr';
  document.querySelectorAll('[data-i18n]').forEach(el => {
    const k = el.getAttribute('data-i18n');
    if (dict[k]) el.textContent = dict[k];
  });
  document.querySelectorAll('[data-i18n-placeholder]').forEach(el => {
    const k = el.getAttribute('data-i18n-placeholder');
    if (dict[k]) el.placeholder = dict[k];
  });
  const label = {en:'ENG',sw:'SWA',so:'SOM',om:'ORM',ar:'ARA'}[lang] || 'ENG';
  const lbl = document.getElementById('activeLangLabel'); if (lbl) lbl.textContent = label;
  const navCta = document.getElementById('navAuthCta');
  if (navCta) navCta.textContent = RC.user() ? dict.nav_dashboard : dict.nav_get_started;
}
