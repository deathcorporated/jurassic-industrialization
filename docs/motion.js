(() => {
  'use strict';
  const root = document.documentElement;
  root.classList.add('js');
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)');
  const hero = document.querySelector('.hero');
  const top = document.querySelector('.top');
  const button = document.getElementById('motion-toggle');
  const sections = [...document.querySelectorAll('#world, #download, #install')];
  const nav = [...document.querySelectorAll('.nav nav a')];
  const video = document.querySelector('.loop-media video');
  const saveData = !!(navigator.connection && navigator.connection.saveData);
  let userPaused = false, inVideoView = false, ticking = false;
  const motionAllowed = () => !reduced.matches && !userPaused;
  const playVideo = () => {
    if (!video) return;
    if (!motionAllowed() || !inVideoView || saveData || document.hidden) { video.pause(); return; }
    if (!video.getAttribute('src') && video.dataset.src) video.src = video.dataset.src;
    video.play().then(() => video.parentElement.classList.add('playing')).catch(() => video.parentElement.classList.remove('playing'));
  };
  const updateMotion = () => {
    root.classList.toggle('motion-off', !motionAllowed());
    if (button) {
      button.hidden = reduced.matches;
      button.setAttribute('aria-pressed', String(userPaused));
      const label = userPaused ? 'Возобновить анимации' : 'Приостановить анимации';
      button.setAttribute('aria-label', label);
      button.title = label;
      button.firstElementChild.textContent = userPaused ? '▶' : 'Ⅱ';
    }
    if (!motionAllowed()) hero?.style.removeProperty('--parallax');
    playVideo();
  };
  if (button) button.addEventListener('click', () => { userPaused = !userPaused; updateMotion(); schedule(); });
  if (reduced.addEventListener) reduced.addEventListener('change', updateMotion);
  else if (reduced.addListener) reduced.addListener(updateMotion);

  function updateScroll() {
    ticking = false;
    const y = window.scrollY || 0;
    top?.classList.toggle('scrolled', y > 24);
    if (hero && motionAllowed() && window.innerWidth > 680 && y < hero.offsetHeight + 200) {
      hero.style.setProperty('--parallax', `${Math.min(77, Math.max(0, y * 0.13))}px`);
    } else hero?.style.removeProperty('--parallax');
    let active = '';
    sections.forEach(section => { if (section.getBoundingClientRect().top <= 170) active = section.id; });
    nav.forEach(link => {
      if (link.hash === `#${active}`) link.setAttribute('aria-current', 'location');
      else link.removeAttribute('aria-current');
    });
  }
  function schedule() { if (!ticking) { ticking = true; requestAnimationFrame(updateScroll); } }
  window.addEventListener('scroll', schedule, {passive: true});
  window.addEventListener('resize', schedule, {passive: true});
  document.addEventListener('visibilitychange', playVideo);
  if ('IntersectionObserver' in window) {
    const reveal = document.querySelectorAll('.section-heading, .role, .team, .dl, .guide, .status, .metrics > div');
    const observer = new IntersectionObserver(entries => {
      entries.forEach(entry => {
        if (!entry.isIntersecting) return;
        entry.target.classList.add('in-view');
        if (entry.target.closest('.metrics')) entry.target.classList.add('metric-animate');
        observer.unobserve(entry.target);
      });
    }, {rootMargin:'0px 0px -3% 0px',threshold:.08});
    reveal.forEach((element, index) => {
      element.classList.add('reveal');
      element.style.setProperty('--reveal-delay', `${(index % 3) * 70}ms`);
      observer.observe(element);
    });
    root.classList.add('motion-ready');
    if (video) new IntersectionObserver(entries => { inVideoView = entries[0].isIntersecting; playVideo(); }, {threshold:.25}).observe(video.parentElement);
  } else inVideoView = true;
  updateMotion();
  schedule();
})();
