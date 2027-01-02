// Les règles sur les couleurs et la vue 3D, vérifiées sur les sources.
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, it } from 'vitest'

const sansCommentaires = (code: string) => code.replace(/\/\*[\s\S]*?\*\/|(?<!:)\/\/.*$/gm, '')

function fautes(fichier: string, source: string): string[] {
  const code = sansCommentaires(source)
  const trouvees: string[] = []
  if (!fichier.endsWith('theme.css') && /#[0-9a-f]{3,8}\b(?!\w*[(;]?\s*=)|\b0x[0-9a-f]{6}\b|\brgba?\(|\bhsla?\(/i.test(code)) trouvees.push(`${fichier} contient une couleur : theme.css`)
  if (/^rendu[\\/]/.test(fichier) && /from 'react/.test(code)) trouvees.push(`${fichier} utilise React : la vue 3D ne connaît pas les panneaux`)
  // « marche » ou « plein » nomment un état, posé sur plusieurs éléments : un style pour la classe seule les déforme tous.
  if (fichier.endsWith('.css') && /(^|[\s,}>])\.(marche|manque|plein|sature|arret|epuise|panne)(?=[\s,{:.>])/m.test(code)) trouvees.push(`${fichier} donne un style à un état seul : écrire .maillon.marche, par exemple`)
  return trouvees
}

it('est respectée par chaque fichier', () => {
  const fichiers = readdirSync(import.meta.dirname, { recursive: true, encoding: 'utf8' }).filter((f) => /\.(tsx?|css)$/.test(f) && !/\.test\./.test(f))
  expect(fichiers.length).toBeGreaterThan(8)
  expect(fichiers.flatMap((f) => fautes(f, readFileSync(join(import.meta.dirname, f), 'utf8')))).toEqual([])
})
it.each([
  ['index.css', 'a { color: #fff }'],
  ['index.css', '.marche, .cotee { display: grid }'],
  ['rendu/b.ts', 'const rouge = 0xff0000'],
  ['rendu/c.ts', "import { useState } from 'react'"],
])('voit une faute dans %s', (fichier, source) => {
  expect(fautes(fichier, source)).toHaveLength(1)
})
