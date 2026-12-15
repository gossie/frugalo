import { useState } from "react"
import type { RetirementPhase } from "../api/accounts"
import DebouncedInput from "../DebouncedInput"

interface RetirementFormProps {
    retirementPhase?: RetirementPhase
}

function RetirementForm(props: RetirementFormProps) {

    const [monthlyAmount, setMonthlyAmount] = useState(props.retirementPhase?.monthlyAmount ?? 0)

    return (
        <div>
            {props.retirementPhase &&
                <DebouncedInput id="monthlyAmount" label="Gewünschter monatlicher Betrag" value={monthlyAmount} onChange={setMonthlyAmount} />
            }       
        </div>
    )
}

export default RetirementForm