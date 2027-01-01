import { expect, it } from 'vitest'
import { grains } from './lien'

it('montre plus de grains quand il passe plus de marchandises', () => {
  expect([0, 3, 450, 9999].map(grains)).toEqual([0, 1, 10, 14])
})
