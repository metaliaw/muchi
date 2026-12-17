@echo off
rem Compila y verifica el backend de MUCHI en Windows. La logica vive en build.sh.
call "%~dp0..\run-bash.cmd" backend/build.sh %*
exit /b %errorlevel%
