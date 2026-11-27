const RC = {
  token: () => localStorage.getItem('rc_access_token'),
  user: () => { try { return JSON.parse(localStorage.getItem('rc_user')||'null'); } catch { return null; } },
  logout() { ['rc_access_token','rc_refresh_token','rc_user'].forEach(k=>localStorage.removeItem(k)); window.location.href='/auth'; },
  async api(path, opts={}) {
    const headers = {'Content-Type':'application/json', ...(opts.headers||{})};
    const t = RC.token(); if (t) headers.Authorization = `Bearer ${t}`;
    const res = await fetch(path, {...opts, headers});
    const data = await res.json().catch(()=>({}));
    if (!res.ok) throw Object.assign(new Error(data?.error?.message || 'Request failed'), {status:res.status, data});
    return data;
  }
};

document.addEventListener('DOMContentLoaded', () => {
  const langBtn = document.getElementById('langMenuBtn');
  const langDropdown = document.getElementById('langDropdown');
  const activeLangLabel = document.getElementById('activeLangLabel');

  if (langBtn && langDropdown) {
    langBtn.addEventListener('click', (e) => { e.stopPropagation(); langDropdown.classList.toggle('hidden'); });
    document.addEventListener('click', () => langDropdown.classList.add('hidden'));
    document.querySelectorAll('[data-lang-code]').forEach((btn) => {
      btn.addEventListener('click', () => { if (activeLangLabel) activeLangLabel.textContent = btn.dataset.langCode; langDropdown.classList.add('hidden'); });
    });
  }

  const mobileMenuBtn = document.getElementById('mobileMenuBtn');
  const mobileMenu = document.getElementById('mobileMenu');
  if (mobileMenuBtn && mobileMenu) mobileMenuBtn.addEventListener('click', () => mobileMenu.classList.toggle('hidden'));

  const user = RC.user();
  document.querySelectorAll('[data-user-name]').forEach(el => el.textContent = user?.display_name || user?.email || user?.phone || 'Guest');
  document.querySelectorAll('[data-user-initials]').forEach(el => {
    const name = (user?.display_name || user?.email || 'RC').trim();
    el.textContent = name.split(/\\s+/).map(p=>p[0]).join('').slice(0,2).toUpperCase();
  });
  document.querySelectorAll('[data-auth-action="logout"]').forEach(el => el.addEventListener('click', (e)=>{e.preventDefault(); RC.logout();}));
  const navAuthCta = document.getElementById('navAuthCta');
  const lang = rcLang();
  if (typeof rcApplyI18n === 'function') rcApplyI18n(lang);
  if (navAuthCta && user) { navAuthCta.textContent = rcT('nav_dashboard'); navAuthCta.href = '/profile'; }
  document.querySelectorAll('[data-lang-code]').forEach(btn => btn.addEventListener('click', ()=> {
    const code = btn.dataset.langCode;
    const map = {ENG:'en',SWA:'sw',SOM:'so',ORM:'om',ARA:'ar'};
    rcSetLang(map[code]||'en');
  }));
  document.querySelectorAll('.lang-pill[data-lang]').forEach(btn => btn.addEventListener('click', ()=> rcSetLang(btn.dataset.lang)));
});
