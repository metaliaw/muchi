@echo off
rem Arranca el backend local de MUCHI en Windows. La logica vive en start.sh.
call "%~dp0..\run-bash.cmd" backend/start.sh %*
exit /b %errorlevel%
