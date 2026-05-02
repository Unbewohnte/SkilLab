import { basicSetup } from "codemirror";
import { EditorView, keymap } from "@codemirror/view";
import { EditorState, Compartment } from "@codemirror/state";
import { startCompletion } from "@codemirror/autocomplete";
import { go } from "@codemirror/lang-go";
import { python } from "@codemirror/lang-python";
import { javascript } from "@codemirror/lang-javascript";
import { java } from "@codemirror/lang-java";
import { cpp } from "@codemirror/lang-cpp";
import { oneDark } from "@codemirror/theme-one-dark";

window.CodeMirrorBundle = {
    EditorView,
    EditorState,
    Compartment, 
    basicSetup,
    keymap,
    startCompletion,
    oneDark,
    languages: {
        go,
        python,
        javascript,
        java,
        cpp
    }
};

document.dispatchEvent(new CustomEvent('CodeMirrorLoaded'));