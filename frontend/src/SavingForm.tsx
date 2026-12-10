import { useEffect, useState, type SubmitEvent } from "react"
import type { Account } from "./model"
import { updateAccount } from "./requests"

interface SavingPlanProps {
  account: Account
  onUpdateAccount: (account: Account) => void
}

function SavingForm(props: SavingPlanProps) {
  const [startBalance, setStartBalance] = useState(props.account.startBalance)
  const [monthlySavings, setMonthlySavings] = useState(props.account.monthlySavings)
  const [interest, setInterest] = useState(props.account.interest * 100)
  const [years, setYears] = useState(props.account.years)

  useEffect(() => {
    updateAccount(props.account.id, props.account.name, startBalance, monthlySavings, interest / 100, years)
      .then(props.onUpdateAccount)
  }, [startBalance, monthlySavings, interest, years])

  return (
    <div>
      <div className="field">
        <label htmlFor={`${props.account.id}-startBalance`}>Startkapital</label>
        <input id={`${props.account.id}-startBalance`} type="number" value={startBalance} onChange={(ev) => setStartBalance(Number(ev.target.value))}></input>
      </div>
      <div className="field">
        <label htmlFor={`${props.account.id}-monthlySavings`}>Monatliche Sparrate</label>
        <input id={`${props.account.id}-monthlySavings`} type="number" value={monthlySavings} onChange={(ev) => setMonthlySavings(Number(ev.target.value))}></input>
      </div>
      <div className="field">
        <label htmlFor={`${props.account.id}-interest`}>Zinsen</label>
        <input id={`${props.account.id}-interest`} type="number" value={interest} onChange={(ev) => setInterest(Number(ev.target.value))}></input>
      </div>
      <div className="field">
        <label htmlFor={`${props.account.id}-years`}>Jahre</label>
        <input id={`${props.account.id}-years`} type="number" value={years} onChange={(ev) => setYears(Number(ev.target.value))}></input>
      </div>
    </div>
  )
}

export default SavingForm