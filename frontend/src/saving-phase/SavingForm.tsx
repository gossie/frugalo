import { useEffect, useRef, useState } from "react"
import type { Account } from "../api/accounts"
import { updateAccount } from "../requests"
import DebouncedInput from "../controls/DebouncedInput"

interface SavingPlanProps {
  account: Account
  yearsOverruled: number
  onUpdateAccount: (account: Account) => void
}

function SavingForm(props: SavingPlanProps) {
  const isInitialMount = useRef(true)

  const [startBalance, setStartBalance] = useState(props.account.startBalance)
  const [monthlySavings, setMonthlySavings] = useState(props.account.monthlySavings)
  const [interest, setInterest] = useState(props.account.interest * 100)
  const [years, setYears] = useState(props.yearsOverruled != 0 ? props.yearsOverruled : props.account.years)

  useEffect(() => {
    if (props.yearsOverruled != 0) {
      setYears(props.yearsOverruled)
    }
  }, [props.yearsOverruled])

  useEffect(() => {
    if (isInitialMount.current) {
      isInitialMount.current = false
      return
    }

    updateAccount(props.account.id, props.account.name, startBalance, monthlySavings, interest / 100, years)
      .then(props.onUpdateAccount)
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