import { useState } from "react"
import type { SavingPlan } from "./model"

interface SavingPlanProps {
    onCalculate: (plan: SavingPlan)=> void
}

function SavingForm(props: SavingPlanProps) {
  const [startBalance, setStartBalance] = useState(350000)
  const [monthlySavings, setMonthlySavings] = useState(2000)
  const [interest, setInterest] = useState(7)
  const [years, setYears] = useState(14)

  const calculate = (ev: SubmitEvent) => {
    ev.preventDefault()

    fetch("http://localhost:5000/calculate", {
      method: "POST",
      body: JSON.stringify({
        startBalance: startBalance,
        monthlySavings: monthlySavings,
        interest: interest / 100,
        years: years
      })
    })
    .then(response => response.json())
    .then(props.onCalculate)
    .catch(err => console.error(err));
  }

  return (
    <>
      <form onSubmit={ev => calculate(ev)}>
        <div className="field">
          <label htmlFor="startBalance">Startkapital</label>
          <input id="startBalance" type="number" value={startBalance} onChange={(ev) => setStartBalance(Number(ev.target.value))}></input>
        </div>
        <div className="field">
          <label htmlFor="monthlySavings">Monatliche Sparrate</label>
          <input id="monthlySavings" type="number" value={monthlySavings} onChange={(ev) => setMonthlySavings(Number(ev.target.value))}></input>
        </div>
        <div className="field">
          <label htmlFor="interest">Zinsen</label>
          <input id="interest" type="number" value={interest} onChange={(ev) => setInterest(Number(ev.target.value))}></input>
        </div>
        <div className="field">
          <label htmlFor="interest">Jahre</label>
          <input id="years" type="number" value={years} onChange={(ev) => setYears(Number(ev.target.value))}></input>
        </div>
        <div className="button-row">
          <button type="submit">Berechnen</button>
        </div>
      </form>
    </>
  )
}

export default SavingForm