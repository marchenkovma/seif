const file = document.getElementById('file');
const button = file.querySelector('button');
const caption = file.querySelector('figcaption');
file.querySelectorAll('li').forEach((li, i) => li.style.setProperty('--i', i));
const hide = (open) => {
  file.querySelectorAll('.entry').forEach((e) => e.setAttribute('aria-hidden', !open));
  file.querySelectorAll('.bytes').forEach((e) => e.setAttribute('aria-hidden', true)); // читать байты вслух незачем
};
hide(false);
button.hidden = false;
button.addEventListener('click', () => {
  const open = file.classList.toggle('open');
  hide(open);
  caption.textContent = open ? file.dataset.open : file.dataset.locked;
  button.textContent = open ? file.dataset.lock : file.dataset.unlock;
});

// Сюда приходят с кнопки Play в README: ролик без звука можно начать сразу.
const video = document.querySelector('video');
const play = () => video.play().catch(() => {});
if (new URLSearchParams(location.search).has('play')) play();
document.querySelector('.brass').addEventListener('click', (e) => {
  e.preventDefault();
  video.scrollIntoView({ block: 'center' });
  play();
});
