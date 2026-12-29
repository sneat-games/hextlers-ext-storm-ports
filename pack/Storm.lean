-- specscore:formalizes feature/storm-ports#req:closed-ports
inductive Decision where | free | closed | spent
  deriving DecidableEq

-- A roll of zero means that nobody has rolled yet, as on every new turn.
def step (roll : Nat) (port ready : Bool) : Decision :=
  if !ready then .spent
  else if roll = 7 ∧ port then .closed else .free

def nextSlot (roll : Nat) (port ready : Bool) : Bool :=
  ready && step roll port ready != .free

-- Only a port price after a seven is refused, for every roll there could be.
theorem success (roll : Nat) (port ready : Bool) :
    step roll port ready = .free ↔ ready ∧ (roll ≠ 7 ∨ port = false) := by
  cases ready <;> cases port <;> by_cases h : roll = 7 <;> simp [step, h]

theorem rejection (roll : Nat) (port ready : Bool) :
    step roll port ready ≠ .free → nextSlot roll port ready = ready := by
  cases ready <;> cases port <;> by_cases h : roll = 7 <;> simp [nextSlot, step, h]

theorem once (roll : Nat) (port ready : Bool) :
    step roll port ready = .free → step roll port (nextSlot roll port ready) = .spent := by
  cases ready <;> cases port <;> by_cases h : roll = 7 <;> simp [nextSlot, step, h]

#print axioms success
#print axioms rejection
#print axioms once

def decision : Decision → String
  | .free => "open" | .closed => "closed" | .spent => "spent"

def slot (ready : Bool) : String := if ready then "ready" else "spent"

-- What the game is told when it asks whether the ports are open.
def answer (roll : Nat) : String :=
  if step roll true true == .closed then "closed Closed this turn" else "open"

def main : IO Unit := do
  for roll in [0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12] do
    for port in [true, false] do
      let facts := s!"{roll} " ++ (if port then "port" else "regular")
      for ready in [true, false] do
        let d := step roll port ready
        let event := if d == .free then "|storm-ports#req:closed-ports storm-ports.open " ++ facts else ""
        IO.println s!"{facts} {slot ready}|{decision d}|{slot (nextSlot roll port ready)}{event}"
  for roll in [0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12] do
    IO.println s!"ask ports {roll}|{answer roll}"
