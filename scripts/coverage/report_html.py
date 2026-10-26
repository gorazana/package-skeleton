"""Self-contained coverage report shell around Go's own escaped source markup."""
import html
import re
from html.parser import HTMLParser
from pathlib import Path

ASSETS = Path(__file__).parent
SOURCE = re.compile(r'<pre\s+class="file"\s+id="(file\d+)"[^>]*>(.*?)</pre>', re.S)


class FileOptions(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.files = {}
        self.current = None

    def handle_starttag(self, tag, attrs):
        if tag == 'option':
            self.current = dict(attrs).get('value')

    def handle_data(self, data):
        if self.current:
            self.files[self.current] = self.files.get(self.current, '') + data

    def handle_endtag(self, tag):
        if tag == 'option':
            self.current = None


def esc(value):
    return html.escape(str(value), quote=True)


def score(value):
    return f'{value:.2f}%' if isinstance(value, (int, float)) else 'N/A'


def meter(value):
    if value is None:
        return '<span class="muted">No executable statements</span>'
    return f'<meter min="0" max="100" value="{value}" aria-label="Statement coverage {score(value)}">{score(value)}</meter>'


def short_path(name, module):
    return name[len(module) + 1:] if module and name.startswith(module + '/') else name


def func_comparison(summary):
    value = summary['go_cross_check']
    if summary.get('go_cross_check_agrees') is True:
        return f'Function-summary comparison: go tool cover -func reports {value:.1f}% (agrees).'
    return (f'Advisory: go tool cover -func reports {value:.1f}%, which differs from the coverprofile. '
            'Its function summary may omit package-level function literals. Coverprofile totals are authoritative.')


def render_html(summary, go_html):
    """Retain source HTML verbatim; fail closed if Go changes its viewer format."""
    options = FileOptions()
    options.feed(go_html)
    sources = dict(SOURCE.findall(go_html))
    names = {re.sub(r' \([\d.]+%\)$', '', name): ident for ident, name in options.files.items()}
    files = summary['files']
    if len(sources) != len(files) or any(cell['file'] not in names or names[cell['file']] not in sources for cell in files):
        raise ValueError('Go HTML source files do not match the coverage profile; cannot build report')
    env = summary.get('environment') or {}
    module = env.get('module', '')
    scope = summary.get('scope', 'root')
    covered, total = summary['covered_statements'], summary['total_statements']
    missed = total - covered
    links, choices, panels = [], [], []
    for cell in files:
        name = cell['file']
        ident = names[name]
        display = short_path(name, module)
        directory, _, filename = display.rpartition('/')
        file_label = f'<strong>{esc(filename)}</strong>' + (f'<small>{esc(directory)}</small>' if directory else '')
        ratio = f"{cell['covered']:,} / {cell['statements']:,} statements"
        links.append(f'<a class="file-link" href="#{ident}" data-name="{esc(display.lower())}">'
                     f'<span class="file-path">{file_label}</span><span class="file-score">{score(cell["percent"])}</span></a>')
        choices.append(f'<option value="{ident}">{esc(display)} ({score(cell["percent"])})</option>')
        body = sources[ident]
        # A separate gutter preserves multiline Go coverage spans without reparsing source.
        numbers = '\n'.join(str(n) for n in range(1, body.count('\n') + 2))
        panels.append(f'<section class="source-file" id="{ident}" aria-label="{esc(display)}" hidden>'
                      f'<div class="source-heading"><h3>{esc(display)}</h3><span>{score(cell["percent"])} · {ratio}</span></div>'
                      f'<div class="code-scroll" tabindex="0" aria-label="Scrollable source for {esc(display)}">'
                      f'<pre class="line-numbers" aria-hidden="true">{numbers}</pre>'
                      f'<pre class="source-code">{body}</pre></div></section>')
    package_rows = ''.join(f'<tr><th scope="row">{esc(short_path(c["package"], module))}</th>'
                           f'<td>{c["files"]:,}</td><td>{c["covered"]:,} / {c["statements"]:,}</td>'
                           f'<td><span>{score(c["percent"])}</span>{meter(c["percent"])}</td></tr>'
                           for c in summary.get('packages', []))
    baseline = summary.get('baseline')
    baseline_text = (f'Measured baseline <strong>{score(baseline.get("measured_percent"))}</strong> · '
                     f'Regression floor <strong>{score(baseline.get("minimum_percent"))}</strong> · '
                     f'Target <strong>{score(baseline.get("target_percent"))}</strong>' if baseline else
                     'No baseline established. Review this measurement, then run the baseline command to establish a regression floor.')
    suites = ''.join(f'<tr><th scope="row">{esc(name)}</th><td>{esc(status)}</td></tr>'
                     for name, status in (summary.get('suites') or {}).items())
    facts = ''.join(f'<div><dt>{esc(key.replace("_", " ").capitalize())}</dt><dd>{esc(value)}</dd></div>'
                    for key, value in env.items())
    limitations = ''.join(f'<li>{esc(item)}</li>' for item in summary.get('limitations', []))
    cross_check = (f'<p class="muted">{esc(func_comparison(summary))}</p>'
                   if summary.get('go_cross_check') is not None else '')
    source_view = (f'<div class="source-toolbar"><label for="files">Jump to source file</label><select id="files">{"".join(choices)}</select></div>'
                   '<div class="source-layout"><aside class="file-browser" aria-label="Source files">'
                   '<div class="filter-row"><label class="sr-only" for="file-filter">Filter source files</label>'
                   '<input id="file-filter" type="search" placeholder="Filter files…" autocomplete="off">'
                   '<button id="clear-filter" type="button" hidden>Clear</button></div>'
                   f'<p id="file-count" class="file-count" role="status">{len(files)} files</p>'
                   f'<nav class="file-list">{"".join(links)}</nav><p id="no-files" hidden>No files match. Clear the filter to see all files.</p></aside>'
                   f'<div class="source-panels">{"".join(panels)}</div></div>' if files else
                   '<p class="empty">No executable statements in this profile yet. Add package behaviour and tests, then run coverage again.</p>')
    return f'''<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>{esc(scope.capitalize())} coverage{(' · ' + esc(module)) if module else ''}</title>
<style>{(ASSETS / 'report.css').read_text(encoding='utf-8')}</style></head>
<body><a class="skip-link" href="#source">Skip to source files</a><main>
<header class="report-header"><div><p class="eyebrow">GO COVERAGE / {esc(scope.upper())} MODULE</p><h1>Statement coverage</h1>
<p class="module">{esc(module) if module else 'Go module'}</p></div><a class="source-jump" href="#source">Explore source <span aria-hidden="true">↘</span></a></header>
<section class="overview" aria-label="Coverage summary"><div class="primary-metric"><p class="metric-label">Statements executed</p>
<p class="total-score">{score(summary['coverage_percent'])}</p>{meter(summary['coverage_percent'])}<p>{covered:,} of {total:,} statements</p></div>
<div class="metric"><p class="metric-label">Unexecuted statements</p><p class="metric-number">{missed:,}</p><p>Statements still to exercise</p></div>
<div class="metric"><p class="metric-label">Source files</p><p class="metric-number">{len(files):,}</p><p>{len(summary.get('zero_coverage_files', [])):,} with zero coverage</p></div>
<div class="metric"><p class="metric-label">Packages</p><p class="metric-number">{len(summary.get('packages', [])):,}</p><p>In this measurement scope</p></div></section>
<section class="baseline" aria-label="Baseline and gate"><div><h2>Baseline &amp; gate</h2><p>{baseline_text}</p></div>
<p id="gate-result">{esc(summary.get('gate', 'Gate not run'))}</p></section>
<details class="packages"><summary>Packages <span>{len(summary.get('packages', []))}</span></summary>
<div class="table-scroll"><table><thead><tr><th scope="col">Package</th><th scope="col">Files</th><th scope="col">Covered statements</th><th scope="col">Coverage</th></tr></thead><tbody>{package_rows}</tbody></table></div></details>
<section id="source" class="source-section"><div class="section-heading"><div><p class="eyebrow">EXPLORE THE MEASUREMENT</p><h2>Source files</h2></div>
<div class="legend" aria-label="Source highlighting"><span class="executed-key">Executed</span><span class="unexecuted-key">Unexecuted</span><span>Not tracked</span></div></div>
{source_view}<noscript><p>Enable JavaScript to navigate source files. Summary and package metrics remain available.</p></noscript></section>
<details class="context"><summary>Measurement details <span>Scope, test suites &amp; environment</span></summary><div class="context-body">
<h2>Test suites</h2><div class="table-scroll"><table><thead><tr><th scope="col">Suite</th><th scope="col">Status</th></tr></thead><tbody>{suites}</tbody></table></div>
<h2>Environment</h2><dl class="facts">{facts}</dl>{cross_check}
{('<h2>Limitations</h2><ul>' + limitations + '</ul>') if limitations else ''}</div></details>
<footer>Coverage shows which statements ran, not that their behaviour is correct. Prioritise missing behaviours and failure paths.<br>Source highlighting generated by Go. Each module is measured separately.</footer>
</main><script>{(ASSETS / 'report.js').read_text(encoding='utf-8')}</script></body></html>'''


def update_gate(path, status):
    page = path.read_text(encoding='utf-8')
    page, count = re.subn(r'(<p id="gate-result">).*?(</p>)', lambda match: match[1] + esc(status) + match[2], page, count=1, flags=re.S)
    if count != 1:
        raise ValueError('HTML coverage report has no gate status marker')
    path.write_text(page, encoding='utf-8')
