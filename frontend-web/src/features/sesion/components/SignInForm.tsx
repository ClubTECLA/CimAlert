import { useCallback, useEffect, useRef, useState } from 'react'
import type { ChangeEvent, SubmitEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { LuShield } from 'react-icons/lu'
import { SysMessage, useSysMessage } from '@/components/ui/SysMessageContext'
import { useAuth } from '@/features/sesion/useAuth'
import {
    GoogleIdentityError,
    googleClientId,
    googleErrorCopy,
    renderGoogleSignInButton,
} from '@/features/sesion/googleIdentity'
import { useLocalStorage } from '@/lib/useLocalStorage'
import { PasswordInput } from './PasswordInput'
import {
    formsInputsDivsStyle,
    formsStyle,
    inputsLabelsStyle,
    inputsStyle,
    submitButtonStyle,
    subtitleStyle,
    titleStyle,
} from './authStyles'

interface SignInFormProps {
    onForgotPassword: () => void
}

interface LoginErrorCopy {
    message: string
    title: string
}

interface SignInFormState {
    email: string
    password: string
    remember: boolean
}

/** Traduce los errores conocidos del login a copy propio, sin exponer detalles técnicos. */
function loginErrorCopy(error: unknown): LoginErrorCopy {
    const status = error instanceof Error && 'status' in error ? error.status : undefined

    if (status === 401) {
        return {
            message: 'El correo o la contraseña no son correctos.',
            title: 'Credenciales no válidas',
        }
    }
    if (status === 429) {
        return {
            message: 'Demasiados intentos. Espera un momento antes de volver a intentarlo.',
            title: 'Sin intentos',
        }
    }

    return {
        message: error instanceof Error && error.message
            ? error.message
            : 'No se pudo iniciar sesión. Inténtalo de nuevo.',
        title: 'Error al iniciar sesión',
    }
}

export function SignInForm({ onForgotPassword }: SignInFormProps) {
    const { showMessage, cleanMessage } = useSysMessage()
    const { login, loginWithGoogle } = useAuth()
    const [securityPreferences, setSecurityPreferences] = useLocalStorage('Preferencias de seguridad')
    const navigate = useNavigate()
    // Evita un segundo envío mientras el primero sigue esperando respuesta. La ref corta al instante
    // (dos envíos en el mismo evento); el estado deshabilita el botón en pantalla.
    const submittingRef = useRef(false)
    const [submitting, setSubmitting] = useState(false)
    const [googleLoading, setGoogleLoading] = useState(false)
    // El formulario puede desmontarse mientras la petición sigue en vuelo (por
    // ejemplo al pasar a recuperación). En ese caso se ignoran navigate y mensajes.
    const activeRef = useRef(true)
    const [pendingGoogleToken, setPendingGoogleToken] = useState<string | null>(null)
    const [termsChecked, setTermsChecked] = useState(false)
    const [privacyChecked, setPrivacyChecked] = useState(false)
    const [form, setForm] = useState<SignInFormState>({
        email: '',
        password: '',
        remember: securityPreferences.remember_in_this_device,
    })

    // El botón de Google lo monta el SDK, pero necesita leer "recordarme" y al provider vigente en el momento
    // en que Google entrega el token, no los del render en que se montó el botón.
    const rememberRef = useRef(form.remember)
    const googleButtonRef = useRef<HTMLDivElement>(null)
    const googlePreparedRef = useRef(false)
    const [googleStatus, setGoogleStatus] = useState<'loading' | 'ready' | 'failed' | 'unconfigured'>(
        googleClientId ? 'loading' : 'unconfigured',
    )

    useEffect(() => {
        activeRef.current = true
        return () => {
            activeRef.current = false
        }
    }, [])

    useEffect(() => {
        rememberRef.current = form.remember
    }, [form.remember])

    const handleChangeInput = (event: ChangeEvent<HTMLInputElement>) => {
        cleanMessage()
        const { name, value, checked } = event.target
        if (name === 'remember') {
            setForm((current) => ({ ...current, remember: checked }))
            return
        }
        setForm((current) => ({ ...current, [name]: value }))
    }

    const finishGoogleSignIn = async (idToken: string, aceptaTerminos = false) => {
        // El popup de Google puede entregar el token cuando el formulario ya se desmontó (por ejemplo al
        // pasar a recuperación): en ese caso no se debe abrir sesión ni tocar el estado del componente.
        if (!activeRef.current || submittingRef.current) return
        submittingRef.current = true
        setSubmitting(true)
        setGoogleLoading(true)
        cleanMessage()

        try {
            await loginWithGoogle(idToken, rememberRef.current, aceptaTerminos)
            setSecurityPreferences((current) => ({ ...current, remember_in_this_device: rememberRef.current }))
            if (!activeRef.current) return
            navigate('/')
        } catch (error) {
            if (!activeRef.current) return
            const status = error instanceof Error && 'status' in error ? error.status : undefined
            if (status === 428 && !aceptaTerminos) {
                setPendingGoogleToken(idToken)
                setTermsChecked(false)
                setPrivacyChecked(false)
                return
            }
            const copy = googleErrorCopy(error)
            showMessage(copy.message, { type: 'inline', color: copy.color, showTime: null, title: copy.title })
        } finally {
            submittingRef.current = false
            if (activeRef.current) {
                setSubmitting(false)
                setGoogleLoading(false)
            }
        }
    }

    // El SDK guarda el callback del primer render: esta ref siempre apunta al handler más reciente.
    const finishGoogleSignInRef = useRef(finishGoogleSignIn)
    useEffect(() => {
        finishGoogleSignInRef.current = finishGoogleSignIn
    })

    const confirmGoogleTerms = () => {
        if (!pendingGoogleToken || !termsChecked || !privacyChecked) return
        const token = pendingGoogleToken
        setPendingGoogleToken(null)
        setTermsChecked(false)
        setPrivacyChecked(false)
        void finishGoogleSignIn(token, true)
    }

    const cancelGoogleTerms = () => {
        setPendingGoogleToken(null)
        setTermsChecked(false)
        setPrivacyChecked(false)
    }

    const prepareGoogleButton = useCallback(() => {
        if (!googleClientId || !googleButtonRef.current) {
            setGoogleStatus(googleClientId ? 'failed' : 'unconfigured')
            return Promise.resolve()
        }
        if (googlePreparedRef.current) return Promise.resolve()
        googlePreparedRef.current = true

        return renderGoogleSignInButton({
            container: googleButtonRef.current,
            onCredential: (idToken) => { void finishGoogleSignInRef.current(idToken) },
        }).then(() => {
            if (activeRef.current) setGoogleStatus('ready')
        }).catch((error: unknown) => {
            googlePreparedRef.current = false
            console.error('Google Sign-In button failed:', error)
            if (!activeRef.current) return
            setGoogleStatus('failed')
            const copy = googleErrorCopy(error)
            showMessage(copy.message, { type: 'inline', color: copy.color, showTime: null, title: copy.title })
        })
    }, [showMessage])

    useEffect(() => {
        void prepareGoogleButton()
    }, [prepareGoogleButton])

    /** Mientras el SDK no está listo se muestra un botón propio: avisa si Google no está configurado o reintenta. */
    const handleGoogleFallback = () => {
        cleanMessage()
        if (!googleClientId) {
            const copy = googleErrorCopy(new GoogleIdentityError(
                'unconfigured',
                'El acceso con Google no está configurado en este sitio. Usa tu correo y contraseña.',
            ))
            showMessage(copy.message, { type: 'inline', color: copy.color, showTime: null, title: copy.title })
            return
        }
        setGoogleStatus('loading')
        void prepareGoogleButton()
    }

    const handleSubmit = async (event: SubmitEvent<HTMLFormElement>) => {
        event.preventDefault()

        if (form.email.length === 0 || form.password.length === 0) {
            showMessage(
                'Asegúrate de rellenar correctamente todos los campos solicitados.',
                { type: 'inline', color: 'red', showTime: null, title: 'Campos Faltantes' },
            )
            return
        }

        if (submittingRef.current) return
        submittingRef.current = true
        setSubmitting(true)

        try {
            await login(form.email, form.password, form.remember)
            setSecurityPreferences((current) => ({ ...current, remember_in_this_device: form.remember }))
            if (!activeRef.current) return
            navigate('/')
        } catch (error) {
            if (!activeRef.current) return
            const copy = loginErrorCopy(error)
            showMessage(copy.message, 'red', copy.title)
        } finally {
            submittingRef.current = false
            if (activeRef.current) setSubmitting(false)
        }
    }

    return (
        <form
            className={formsStyle}
            onSubmit={handleSubmit}
        >
            <h1 className={titleStyle}>Iniciar sesión</h1>
            <span className={subtitleStyle}>Usa tu correo institucional. Las cuentas las crea un administrador</span>
            <SysMessage />
            <div className={formsInputsDivsStyle}>
                <label htmlFor="auth-email" className={inputsLabelsStyle}>Correo institucional</label>
                <input
                    id="auth-email"
                    type="email"
                    autoComplete="email"
                    className={inputsStyle}
                    value={form.email}
                    onChange={handleChangeInput}
                    name="email"
                    disabled={submitting}
                    required
                />
            </div>
            <PasswordInput
                id="auth-password"
                label="Contraseña"
                autoComplete="current-password"
                value={form.password}
                onChange={handleChangeInput}
                name="password"
                disabled={submitting}
                required
            />
            <div className="flex w-full flex-wrap items-center gap-x-2 gap-y-1 text-sm text-ink-secondary">
                <label className="flex flex-1 cursor-pointer items-center gap-2 whitespace-nowrap">
                    <input
                        type="checkbox"
                        name="remember"
                        checked={form.remember}
                        onChange={handleChangeInput}
                        disabled={submitting}
                        className="size-4.5 accent-brand disabled:cursor-not-allowed"
                    />
                    Recordarme en este dispositivo
                </label>
                {/* Las cuentas web las gestiona un administrador; este enlace permite recuperar su contraseña. */}
                <button
                    type="button"
                    onClick={onForgotPassword}
                    disabled={submitting}
                    className="text-right text-blue-600 hover:underline decoration-blue-600 underline-offset-3 disabled:cursor-not-allowed disabled:opacity-60"
                >¿Olvidaste tu contraseña?</button>
            </div>
            <button
                type="submit"
                className={submitButtonStyle}
                disabled={submitting}
            >{submitting && !googleLoading ? 'Ingresando…' : 'Iniciar sesión'}</button>
            <div className="flex w-full items-center gap-4.75">
                <span className="h-px flex-1 bg-line-soft" />
                <span className="text-sm text-ink-muted">O</span>
                <span className="h-px flex-1 bg-line-soft" />
            </div>
            {/* El botón real lo monta Google Identity Services; el propio solo ocupa el lugar mientras carga. */}
            <div className="relative flex h-15 w-full items-center justify-center">
                <div
                    ref={googleButtonRef}
                    inert={submitting}
                    aria-hidden={submitting}
                    className={submitting
                        ? 'pointer-events-none flex w-full justify-center opacity-60'
                        : 'flex w-full justify-center'}
                />
                {googleStatus !== 'ready' && (
                    <button
                        type="button"
                        onClick={handleGoogleFallback}
                        disabled={googleStatus === 'loading' || submitting}
                        className="
                            absolute inset-0 flex items-center justify-center gap-3 rounded-[51px]
                            border border-line-soft bg-white px-7
                            text-base font-semibold text-ink
                            shadow-raised hover:bg-subtle disabled:cursor-not-allowed disabled:opacity-60
                        "
                    >
                        <img src="/auth/google.svg" alt="" className="size-5.25" />
                        {googleStatus === 'loading' ? 'Cargando Google…' : 'Continuar con Google'}
                    </button>
                )}
                {googleLoading && (
                    <div className="pointer-events-none absolute inset-0 z-10 flex items-center justify-center rounded-[51px] bg-white/80 text-sm font-semibold text-ink">
                        Conectando con Google…
                    </div>
                )}
            </div>
            <div className="flex w-full items-center gap-2.5 rounded-[14px] bg-subtle px-3.5 py-3">
                <LuShield className="size-4.5 shrink-0 text-ink-secondary" />
                <span className="text-caption text-ink-secondary">¿Eres ciudadano? Descarga la app CimAlert para reportar incidentes.</span>
            </div>
            {pendingGoogleToken && (
                <div
                    role="dialog"
                    aria-modal="true"
                    aria-labelledby="google-terms-title"
                    className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
                >
                    <div className="flex w-full max-w-sm flex-col gap-4 rounded-[14px] bg-white p-5 shadow-raised">
                        <h2 id="google-terms-title" className="text-base font-semibold text-ink">
                            Términos y Condiciones
                        </h2>
                        <p className="text-sm text-ink-secondary">
                            Para crear tu cuenta con Google necesitas aceptar los Términos y Condiciones.
                        </p>
                        <label className="flex cursor-pointer items-start gap-2 text-sm text-ink-secondary">
                            <input
                                type="checkbox"
                                checked={termsChecked}
                                onChange={(e) => setTermsChecked(e.target.checked)}
                                className="mt-0.5 size-4.5 accent-brand"
                            />
                            <span>
                                He leído y acepto los{' '}
                                <a
                                    href="/terminos"
                                    target="_blank"
                                    rel="noreferrer"
                                    className="text-blue-600 hover:underline underline-offset-3"
                                >Términos y Condiciones</a>
                            </span>
                        </label>
                        <label className="flex cursor-pointer items-start gap-2 text-sm text-ink-secondary">
                            <input
                                type="checkbox"
                                checked={privacyChecked}
                                onChange={(e) => setPrivacyChecked(e.target.checked)}
                                className="mt-0.5 size-4.5 accent-brand"
                            />
                            <span>
                                He leído y acepto los{' '}
                                <a
                                    href="/privacidad"
                                    target="_blank"
                                    rel="noreferrer"
                                    className="text-blue-600 hover:underline underline-offset-3"
                                >Avisos de Privacidad</a>
                            </span>
                        </label>
                        <div className="flex justify-end gap-2">
                            <button
                                type="button"
                                onClick={cancelGoogleTerms}
                                className="rounded-lg px-3 py-2 text-sm text-ink-secondary hover:bg-subtle"
                            >Cancelar</button>
                            <button
                                type="button"
                                onClick={confirmGoogleTerms}
                                disabled={!termsChecked || !privacyChecked}
                                className={submitButtonStyle}
                            >Aceptar y continuar</button>
                        </div>
                    </div>
                </div>
            )}
        </form>
    )
}
