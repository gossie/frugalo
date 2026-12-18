import { useEffect, useState } from "react"

interface DebouncedInputProps {
    id: string
    label: string
    value: number
    onChange: (value: number) => void
}

function DebouncedInput(props: DebouncedInputProps) {
    const [value, setValue] = useState(props.value)

    useEffect(() => {
        setValue(props.value)
    }, [props.value])

    useEffect(() => {
        const timeoutId = setTimeout(() => props.onChange(value), 250)
        return () => clearTimeout(timeoutId)
    }, [value])

    return (
        <div className="field">
            <label htmlFor={props.id}>{props.label}</label>
            <input id={props.id} type="number" value={value} onChange={(ev) => setValue(Number(ev.target.value))}></input>
        </div>
    )
}

export default DebouncedInput