// Pruebas end-to-end: un navegador real recorre MUCHI de punta a punta.
// Detrás está el BFF de verdad con una API falsa (ver e2e/fake_bff.py), así que
// cada prueba pasa por el contrato real entre el front y el servidor.
import { test, expect } from '@playwright/test'

const searchBox = (page) => page.getByRole('textbox', { name: 'One card or your list of cards' })
const searchButton = (page) => page.getByRole('button', { name: 'Search', exact: true })

test.beforeEach(async ({ page }) => {
  await page.goto('/')
})

test('la portada carga los juegos que nombra la API', async ({ page }) => {
  await expect(page.getByRole('heading', { level: 1 })).toContainText('MUCHI')
  const game = page.getByLabel('Game')
  await expect(game.locator('option')).toHaveText(['Digimon Card Game', 'Magic: The Gathering'])
})

test('una búsqueda muestra las ofertas y marca la más barata', async ({ page }) => {
  await searchBox(page).fill('Agumon\nCarta Inexistente')
  await searchButton(page).click()

  await expect(page.getByText('Completed: 2 of 2 cards')).toBeVisible()
  await expect(page.getByText('Lowest seen')).toBeVisible()
  await expect(page.getByText('CLP 900').first()).toBeVisible()

  // La oferta más barata es la de Tienda Sur, y solo ella lleva la marca.
  const cheapest = page.getByText('🐾 the cheapest')
  await expect(cheapest).toHaveCount(1)
  await expect(cheapest.locator('..')).toContainText('Tienda Sur')

  // La carta sin ofertas se avisa, no se esconde.
  await expect(page.getByText('Carta Inexistente: no offers.')).toBeVisible()
})

test('una cantidad fuera del límite se rechaza con su motivo', async ({ page }) => {
  await searchBox(page).fill('100 Agumon')
  await searchButton(page).click()
  await expect(page.getByText(/quantities from 1 to 99/)).toBeVisible()
  await expect(page.getByText(/Completed:/)).toHaveCount(0)
})

test('el sitio cambia de idioma con el selector ES / EN', async ({ page }) => {
  await page.getByRole('button', { name: 'ES', exact: true }).click()
  await expect(page.getByRole('button', { name: 'Buscar', exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'EN', exact: true }).click()
  await expect(searchButton(page)).toBeVisible()
})

test('el modo oscuro se recuerda al recargar', async ({ page, isMobile }) => {
  // En el celular el panel de Muchi se pliega en un botón de esquina.
  test.skip(isMobile, 'El interruptor vive en el panel de escritorio')
  const html = page.locator('html')
  await expect(html).toHaveAttribute('data-tema', 'claro')

  await page.getByLabel('Dark mode').check()
  await expect(html).toHaveAttribute('data-tema', 'oscuro')

  await page.reload()
  await expect(html).toHaveAttribute('data-tema', 'oscuro')
})
