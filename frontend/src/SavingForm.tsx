import { useState, type SubmitEvent } from "react"
import type { Account, SavingPlan } from "./model"
import { calculateSavingPlan, updateAccount } from "./requests"

interface SavingPlanProps {
  account: Account
  onUpdateAccount: (account: Account) => void
  onCalculate: (plan: SavingPlan) => void
}

function SavingForm(props: SavingPlanProps) {
  const [startBalance, setStartBalance] = useState(props.account.startBalance)
  const [monthlySavings, setMonthlySavings] = useState(props.account.monthlySavings)
  const [interest, setInterest] = useState(props.account.interest * 100)
  const [years, setYears] = useState(props.account.years)

  const calculate = (ev: SubmitEvent<HTMLFormElement>) => {
    ev.preventDefault()

    updateAccount(props.account.id, props.account.name, startBalance, monthlySavings, interest / 100, years)
      .then(props.onUpdateAccount)
      .then(() => calculateSavingPlan(props.account.id))
      .then(props.onCalculate)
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