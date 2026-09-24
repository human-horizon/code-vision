import { describe, expect, it } from 'vitest'
import { checkTauri, isTauri } from '~/lib/tauri'

describe('tauri detection', () => {
    it('is false in plain jsdom', () => {
        expect(checkTauri()).toBe(false)
        expect(isTauri).toBe(false)
    })
})
