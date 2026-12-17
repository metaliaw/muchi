@echo off
rem Drena la cola de items de MUCHI en Windows. La logica vive en clean-queue.sh.
call "%~dp0..\run-bash.cmd" backend/clean-queue.sh %*
exit /b %errorlevel%
