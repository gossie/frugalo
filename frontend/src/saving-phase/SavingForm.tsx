import { useEffect, useRef, useState } from "react"
import type { Account } from "../api/accounts"
import { updateAccount } from "../requests"
import DebouncedInput from "../DebouncedInput"

interface SavingPlanProps {
  account: Account
  onUpdateAccount: (account: Account) => void
}

function SavingForm(props: SavingPlanProps) {
  const isInitialMount = useRef(true)

  const [startBalance, setStartBalance] = useState(props.account.startBalance)
  const [monthlySavings, setMonthlySavings] = useState(props.account.monthlySavings)
  const [interest, setInterest] = useState(props.account.interest * 100)
  const [years, setYears] = useState(props.account.years)

  useEffect(() => {
    if (isInitialMount.current) {
      isInitialMount.current = false
      return
    }

    const timeoutId = setTimeout(() => {
      updateAccount(props.account.id, props.account.name, startBalance, monthlySavings, interest / 100, years)
        .then(props.onUpdateAccount)
      }, 50)
    return () => clearTimeout(timeoutId)
  }, [startBalance, monthlySavings, interest, years])

  return (
    <div>
      <DebouncedInput id={`${props.account.id}-startBalance`} label="Startkapital" value={startBalance} onChange={setStartBalance} />
      <DebouncedInput id={`${props.account.id}-monthlySavings`} label="Monatliche Sparrate" value={monthlySavings} onChange={setMonthlySavings} />
      <DebouncedInput id={`${props.account.id}-interest`} label="Zinsen" value={interest} onChange={setInterest} />
      <DebouncedInput id={`${props.account.id}-years`} label="Jahre" value={years} onChange={setYears} />
    </div>
  )
}

export default SavingForm