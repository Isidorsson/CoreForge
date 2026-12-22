import { describe, it, expect, vi, beforeEach } from "vitest"
import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { MemoryRouter, Route, Routes } from "react-router-dom"
import { PlayButton } from "./PlayButton"

vi.mock("@wails/go/main/App", () => ({ PlayClient: vi.fn(async () => {}) }))
const App = await import("@wails/go/main/App")

const renderButton = (configured: boolean) =>
  render(
    <MemoryRouter>
      <Routes>
        <Route path="/" element={<PlayButton configured={configured} loading={false} run={(_key, fn) => fn()} />} />
        <Route path="/settings" element={<p>settings page</p>} />
      </Routes>
    </MemoryRouter>,
  )

beforeEach(() => vi.clearAllMocks())

describe("PlayButton", () => {
  it("starts the client", async () => {
    renderButton(true)
    await userEvent.click(screen.getByRole("button", { name: "Play" }))
    expect(App.PlayClient).toHaveBeenCalledTimes(1)
  })

  it("leads to Settings without a client", async () => {
    renderButton(false)
    await userEvent.click(screen.getByRole("button", { name: "Add game client" }))
    expect(await screen.findByText("settings page")).toBeInTheDocument()
    expect(App.PlayClient).not.toHaveBeenCalled()
  })
})
