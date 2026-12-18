import RetirementForm from "./RetirementForm"
import RetirementYears from "./RetirementYears"
import { type RetirementPhase as RP } from "../api/accounts"
import { useCallback, useEffect, useState } from "react"
import { getRetirementPhase } from "../requests"

function RetirementPhase() {
    const [retirementPhase, setRetirementPhase] = useState<RP>()

    const loadRetirementPhase = useCallback(() => {
        getRetirementPhase()
            .then(setRetirementPhase)
    }, [])

    useEffect(() => {
        loadRetirementPhase()
    }, [loadRetirementPhase])

    return (
        <div>
            <h1>Entsparphase</h1>
            { retirementPhase && 
                <div>
                    <RetirementForm retirementPhase={retirementPhase} onRetirementPhaseUpdate={setRetirementPhase} />
                    <RetirementYears years={retirementPhase.years} />
                </div>
            }
        </div>
    )
}

export default RetirementPhase