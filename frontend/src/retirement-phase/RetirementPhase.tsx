import { useState } from "react"
import RetirementForm from "./RetirementForm"
import RetirementYears from "./RetirementYears"
import { type RetirementPhase as RP } from "../api/accounts"

interface RetirementPhaseProps {
    retirementPhase?: RP
    onRetirementPhaseUpdate: (rp: RP) => void
}

function RetirementPhase(props: RetirementPhaseProps) {
    return (
        <div>
            <h1>Entsparphase</h1>
            { props.retirementPhase && 
                <div>
                    <RetirementForm retirementPhase={props.retirementPhase} onRetirementPhaseUpdate={props.onRetirementPhaseUpdate} />
                    <RetirementYears years={props.retirementPhase.years} />
                </div>
            }
        </div>
    )
}

export default RetirementPhase