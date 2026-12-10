import { useEffect, useState } from "react"
import type { Account } from "./api/accounts"
import { updateAccount } from "./requests"
import DebouncedInput from "./DebouncedInput"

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
      <DebouncedInput id={`${props.account.id}-startBalance`} label="Startkapital" value={props.account.startBalance} onChange={setStartBalance} />
      <DebouncedInput id={`${props.account.id}-monthlySavings`} label="Monatliche Sparrate" value={props.account.monthlySavings} onChange={setMonthlySavings} />
      <DebouncedInput id={`${props.account.id}-interest`} label="Zinsen" value={props.account.startBalance} onChange={setInterest} />
      <DebouncedInput id={`${props.account.id}-years`} label="Jahre" value={props.account.years} onChange={setYears} />
    </div>
  )
}

export default SavingForm