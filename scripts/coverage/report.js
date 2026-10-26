(function () {
  'use strict';
  const select = document.getElementById('files');
  if (!select) return;
  const links = Array.from(document.querySelectorAll('.file-link'));
  const panels = Array.from(document.querySelectorAll('.source-file'));
  const filter = document.getElementById('file-filter');
  const clear = document.getElementById('clear-filter');
  const count = document.getElementById('file-count');
  const noFiles = document.getElementById('no-files');
  function showFile(id) {
    const target = panels.find(panel => panel.id === id) || panels[0];
    if (!target) return;
    panels.forEach(panel => { panel.hidden = panel !== target; });
    links.forEach(link => {
      if (link.hash === '#' + target.id) link.setAttribute('aria-current', 'true');
      else link.removeAttribute('aria-current');
    });
    select.value = target.id;
  }
  function applyFilter() {
    const query = filter.value.toLocaleLowerCase().trim();
    let shown = 0;
    links.forEach(link => {
      link.hidden = !link.dataset.name.includes(query);
      if (!link.hidden) shown += 1;
    });
    count.textContent = shown + ' of ' + links.length + ' files';
    noFiles.hidden = shown > 0;
    clear.hidden = filter.value.length === 0;
  }
  select.addEventListener('change', function () {
    showFile(select.value);
    location.hash = select.value;
  });
  links.forEach(link => link.addEventListener('click', function () { showFile(link.hash.slice(1)); }));
  window.addEventListener('hashchange', function () {
    if (/^#file\d+$/.test(location.hash)) showFile(location.hash.slice(1));
  });
  filter.addEventListener('input', applyFilter);
  clear.addEventListener('click', function () {
    filter.value = '';
    applyFilter();
    filter.focus();
  });
  showFile(location.hash.slice(1));
}());
