#!/usr/bin/env python3
"""Exercise real keyboard/checkbox interactions in a pseudo-terminal (POSIX)."""
import errno
import os
from pathlib import Path
import re
import select
import signal
import struct
import subprocess
import sys
import tempfile
import time

if os.name != 'posix':
    print('PTY smoke is POSIX-only; portable console decision/interaction tests run in Go on every OS.')
    sys.exit(0)
import fcntl
import pty
import termios

ROOT = Path(__file__).resolve().parents[2]
CSI = re.compile(rb'\x1b\[[0-?]*[ -/]*[@-~]')
OSC = re.compile(rb'\x1b\][^\x07]*(?:\x07|\x1b\\)')
SGR = re.compile(rb'\x1b\[([0-9;]*)m')


class Session:
    def __init__(self, command, no_color, rows=34, cols=100):
        self.data = bytearray()
        self.cursor = 0
        self.status = None
        self.pid, self.fd = pty.fork()
        if self.pid == 0:
            os.chdir(ROOT)
            env = dict(os.environ, TERM='xterm-256color', COLORTERM='truecolor')
            for key in ('CI','CLICOLOR_FORCE','FORCE_COLOR','NO_COLOR'):
                env.pop(key, None)
            if no_color:
                env['NO_COLOR'] = '1'
            os.execve(command[0], command, env)
        fcntl.ioctl(self.fd, termios.TIOCSWINSZ, struct.pack('HHHH', rows, cols, 0, 0))

    def pump(self, duration=0.1):
        until = time.monotonic()+duration
        while time.monotonic()<until:
            if select.select([self.fd], [], [], min(0.05, max(0, until-time.monotonic())))[0]:
                try:
                    data = os.read(self.fd, 65536)
                except OSError as exc:
                    if exc.errno == errno.EIO:
                        return
                    raise
                if not data:
                    return
                self.data.extend(data)
                # Respond to colour/background queries like a real terminal.
                if b'\x1b]11;?' in data:
                    os.write(self.fd, b'\x1b]11;rgb:0000/0000/0000\x07')
                if b'\x1b]10;?' in data:
                    os.write(self.fd, b'\x1b]10;rgb:ffff/ffff/ffff\x07')
                if b'\x1b[6n' in data:
                    os.write(self.fd, b'\x1b[1;1R')

    def expect(self, text, timeout=20):
        deadline=time.monotonic()+timeout
        needle=text.encode()
        while time.monotonic()<deadline:
            self.pump()
            clean=CSI.sub(b'',OSC.sub(b'',bytes(self.data[self.cursor:])))
            if needle in clean:
                return
        raise AssertionError(f'Terminal did not show {text!r}. Tail:\n'+self.clean()[-5000:])

    def clean(self):
        return CSI.sub(b'',OSC.sub(b'',bytes(self.data))).decode('utf-8', errors='replace')

    def send(self, keys):
        self.cursor=len(self.data)
        os.write(self.fd,keys)
        self.pump(0.22)

    def finish(self, allowed=(0,), timeout=15):
        deadline=time.monotonic()+timeout
        while time.monotonic()<deadline:
            self.pump()
            pid,status=os.waitpid(self.pid,os.WNOHANG)
            if pid:
                self.status=os.waitstatus_to_exitcode(status)
                if self.status not in allowed:
                    raise AssertionError(f'terminal exited {self.status}: {self.clean()[-4000:]}')
                return
        raise AssertionError('Terminal did not exit after cancellation')

    def close(self):
        if self.status is None:
            try:
                os.kill(self.pid,signal.SIGTERM)
                deadline=time.monotonic()+2
                while time.monotonic()<deadline:
                    self.pump(0.05)
                    pid,_=os.waitpid(self.pid,os.WNOHANG)
                    if pid:
                        break
                else:
                    os.kill(self.pid,signal.SIGKILL)
                    os.waitpid(self.pid,0)
            except ProcessLookupError:
                pass
        os.close(self.fd)


def run(binary, output, no_color, complete, rows=34, cols=100):
    session=Session([str(binary),'--ui=rich','--owner','gorazana','--name','terminal-smoke','--package','smoke','--output',str(output)],no_color,rows,cols)
    try:
        session.expect('GORAZANA · Package studio')
        session.expect('Name your package')
        session.send(b'\r'); session.send(b'\r')
        session.expect('Describe it')
        for _ in range(3):session.send(b'\r')
        session.expect('What kind of package is this?')
        if not complete:
            # Resize while a select is visible; cancellation must still restore
            # the terminal and never write a package.
            fcntl.ioctl(session.fd,termios.TIOCSWINSZ,struct.pack('HHHH',24,62,0,0))
            os.kill(session.pid,signal.SIGWINCH)
            session.send(b'\x03')
            session.finish((0,130))
        else:
            session.send(b'\r')
            session.expect('How should apps install it?');session.send(b'\r')
            session.expect('Include examples')
            session.send(b' ');session.send(b'\x1b[B');session.send(b' ');session.send(b'\r')
            session.expect('Which Goravel services will your package use?')
            # Locate native services by name, not their position in Goravel's
            # extensible registry. Also exercise the actual search UI.
            for name in (b'config', b'log'):
                session.send(b'/')
                session.send(name)
                session.send(b'\x1b')  # Apply the filter without advancing.
                session.send(b' ')      # Toggle the matching checkbox.
                session.send(b'\x1b')  # Clear the filter, retaining selection.
            session.send(b'\r')
            session.expect('Which files may apps copy and customise?');session.send(b'\r')
            session.expect('Allow full-source copying?');session.send(b'\r')
            session.expect('Where should your package be created?');session.send(b'\r')
            session.expect('New package folder path');session.send(b'\r')
            session.expect('Please check your choices')
            session.expect('Ready?');session.send(b'\r')
            session.finish()
            assert 'config, log' in session.clean(), 'Checkbox selections were not retained in the preview'
            assert '[x]' in session.clean(), 'The rich form did not render selected checkboxes'
        if output.exists():
            raise AssertionError('Cancelled terminal flow wrote the destination')
        if no_color:
            for parameters in SGR.findall(bytes(session.data)):
                codes=[int(value) for value in parameters.split(b';') if value]
                if any(30<=value<=49 or 90<=value<=107 for value in codes):
                    raise AssertionError('NO_COLOR output contained a colour escape')
        print('PASS: rich checkbox/select preview and safe cancel' if complete else 'PASS: colourful selection, terminal resize and Ctrl-C cancellation')
    finally:
        session.close()


def run_help(binary, cols, extra=(), no_color=False):
    session = Session([str(binary), '--help', *extra], no_color, 24, cols)
    try:
        session.finish(timeout=15)
        clean = session.clean().replace('\r', '')
        for heading in ('GORAZANA', 'Examples', 'Start here', 'Package details', 'Starter code', 'Terminal'):
            assert heading in clean, f'Help omitted {heading!r}'
        # Help contains ordinary Latin text, so characters equal terminal cells.
        assert all(len(line) <= cols - 2 for line in clean.splitlines()), 'Help overflowed the terminal width'
        coloured = any(any(30 <= int(code) <= 49 or 90 <= int(code) <= 107
                          for code in parameters.split(b';') if code)
                       for parameters in SGR.findall(bytes(session.data)))
        expected = not no_color and not extra
        assert coloured == expected, f'Help colour policy failed: {extra}, NO_COLOR={no_color}'
        print(f'PASS: help layout at {cols} columns, colours={coloured}')
    finally:
        session.close()


def main():
    if not (ROOT/'cmd/configure').is_dir():
        print('Generator PTY smoke is only run in the skeleton; generated packages retain portable consumer UI tests.')
        return
    with tempfile.TemporaryDirectory(prefix='gorazana-terminal-') as temporary:
        folder=Path(temporary)
        binary=folder/'configure'
        build=[os.environ.get('GO','go'),'build','-mod=readonly']
        coverage=os.environ.get('GORAZANA_INTEGRATION_COVERDIR')
        if coverage:
            # The coverage runner records what the real binary executed in a
            # pseudo-terminal; the sessions inherit GOCOVERDIR from the environment.
            build+=['-cover','-covermode=atomic','-coverpkg=./...']
            os.environ['GOCOVERDIR']=coverage
        subprocess.run(build+['-o',str(binary),'./cmd/configure'],cwd=ROOT,check=True)
        for cols in (20, 62, 80, 100):
            run_help(binary, cols)
        for extra in (('--no-color',), ('--accessible',), ('--ui=plain',)):
            run_help(binary, 80, extra)
        run_help(binary, 80, no_color=True)
        for rows, cols in ((24, 62), (24, 80), (34, 100)):
            run(binary,folder/f'cancelled-monochrome-{cols}',True,True,rows,cols)
        run(binary,folder/'cancelled-colour',False,False)


if __name__=='__main__':
    main()
