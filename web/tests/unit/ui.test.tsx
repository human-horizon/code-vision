import { afterEach, describe, expect, it } from 'vitest'
import { cleanup, render, screen } from '@solidjs/testing-library'
import { Button } from '~/ui/button'
import { Tab } from '~/ui/tabs'
import { Badge } from '~/ui/badge'

afterEach(cleanup)

describe('ui primitives', () => {
    it('renders button with variant classes', () => {
        render(() => <Button variant="success">Save</Button>)
        const el = screen.getByRole('button', { name: 'Save' })
        expect(el.className).toContain('bg-green')
    })

    it('merges custom class', () => {
        render(() => <Button class="mt-4">Go</Button>)
        const el = screen.getByRole('button', { name: 'Go' })
        expect(el.className).toContain('mt-4')
        expect(el.className).toContain('bg-blue')
    })

    it('renders active tab with accent styles', () => {
        render(() => <Tab active>Explorer</Tab>)
        const el = screen.getByRole('button', { name: 'Explorer' })
        expect(el.className).toContain('text-yellow')
    })

    it('renders badge with tone', () => {
        render(() => <Badge tone="orange">function</Badge>)
        const el = screen.getByText('function')
        expect(el.className).toContain('text-orange')
    })
})
