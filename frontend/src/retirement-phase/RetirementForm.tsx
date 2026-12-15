import { useEffect, useRef, useState } from "react"
import type { RetirementPhase } from "../api/accounts"
import DebouncedInput from "../DebouncedInput"
import { updateRetirementPhase } from "../requests"

interface RetirementFormProps {
    retirementPhase: RetirementPhase
}

function RetirementForm(props: RetirementFormProps) {
    const isInitialMount = useRef(true)

    const [monthlyAmount, setMonthlyAmount] = useState(props.retirementPhase.monthlyAmount)
    const [retirementYears, setRetirementYears] = useState(props.retirementPhase.retirementYears)
    const [monthlyPension, setMonthlyPension] = useState(props.retirementPhase.monthlyPension)
    const [yearsWithoutPension, setYearsWithoutPension] = useState(props.retirementPhase.yearsWithoutPension)

    useEffect(() => {
        if (isInitialMount.current) {
            isInitialMount.current = false
            return
        }

        updateRetirementPhase(monthlyAmount, retirementYears, monthlyPension, yearsWithoutPension)
            .then(retirementPhase => {
                setMonthlyAmount(retirementPhase.monthlyAmount)
                setRetirementYears(retirementPhase.retirementYears)
                setMonthlyPension(retirementPhase.monthlyPension)
                setYearsWithoutPension(retirementPhase.yearsWithoutPension)
            })
    }, [monthlyAmount, retirementYears, monthlyPension, yearsWithoutPension])

    return (
        <div>
            {props.retirementPhase &&
                <div>
                    <DebouncedInput id="monthlyAmount" label="Gewünschter monatlicher Betrag" value={monthlyAmount} onChange={setMonthlyAmount} />
                    <DebouncedInput id="retirementYears" label="Rentenjahre" value={retirementYears} onChange={setRetirementYears} />
                    <DebouncedInput id="monthlyPension" label="Gesetliche Rente" value={monthlyPension} onChange={setMonthlyPension} />
                    <DebouncedInput id="yearsWithoutPension" label="Jahre bis zur gesetzlichen Rente" value={yearsWithoutPension} onChange={setYearsWithoutPension} />
                </div>
            }       
        </div>
    )
}

export default RetirementForm