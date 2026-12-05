import { forwardRef, useEffect, useImperativeHandle, useRef, useState } from 'react'
import * as monaco from 'monaco-editor'

export interface EditorProps {
  value?: string
  options?: monaco.editor.IStandaloneEditorConstructionOptions
  className?: string
  onChange?: (val: string) => void
  onBlur?: () => void
  onFocus?: () => void
  onInited?: (editor: monaco.editor.IStandaloneCodeEditor) => void
}

export const MonacoEditor = forwardRef<monaco.editor.IStandaloneCodeEditor | undefined, EditorProps>((props, ref) => {
  const el = useRef<HTMLDivElement>(null)
  const [editor, setEditor] = useState<monaco.editor.IStandaloneCodeEditor>()

  useImperativeHandle(ref, () => editor, [editor])

  useEffect(() => {
    if (!editor) return
    if (props.value === undefined) return
    if (props.value === editor.getValue()) return
    editor.setValue(props.value || '')
  }, [editor, props.value])

  useEffect(() => {
    if (!editor || !props.options) return
    editor.updateOptions(props.options)
  }, [editor, props.options])

  useEffect(() => {
    if (!editor) return
    props.onInited?.(editor)
  }, [editor])

  useEffect(() => {
    if (!el.current) return
    const editor = monaco.editor.create(el.current, {
      ...props.options,
      value: props.value || '',
    })

    setEditor(editor)

    editor.onDidChangeModelContent(() => props.onChange?.(editor.getValue()))
    editor.onDidBlurEditorText(() => props.onBlur?.())
    editor.onDidFocusEditorText(() => props.onFocus?.())

    return () => {
      editor.dispose()
    }
  }, [])

  return (
    <div ref={el} className={props.className}></div>
  )
})

MonacoEditor.displayName = 'MonacoEditor'
