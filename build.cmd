@echo off
rem Verifica y construye MUCHI en Windows. La logica vive en build.sh.
call "%~dp0run-bash.cmd" build.sh %*
exit /b %errorlevel%
