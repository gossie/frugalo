interface LabeledInputProps {
    id: string
    type?: string
    label: string
    value: string
    onChange: (v: string) => void
}

function LabeledInput(props: LabeledInputProps) {

    return (
        <div className="field">
            <label htmlFor={props.id}>{props.label}</label>
            <input type={props.type ?? "text"} id={props.id} value={props.value} onChange={ev => props.onChange(ev.target.value)}/>
        </div>
    )
}

export default LabeledInput