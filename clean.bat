@echo off
setlocal

if exist fluxpost.exe del /f /q fluxpost.exe
if exist fluxpost del /f /q fluxpost

if exist build rd /s /q build
if exist dist rd /s /q dist
if exist man rd /s /q man

if exist packaging\arch\src rd /s /q packaging\arch\src
if exist packaging\arch\pkg rd /s /q packaging\arch\pkg

for %%F in (packaging\arch\*.pkg.tar* packaging\arch\*.sig) do (
    if exist "%%F" del /f /q "%%F"
)

echo Clean complete.
