@echo off
rem Corre los tests de MUCHI en Windows. La logica vive en test.sh.
call "%~dp0run-bash.cmd" test.sh %*
exit /b %errorlevel%
