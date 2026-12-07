import { useEffect, type ReactNode } from "react";
import { Link } from "react-router-dom";
import { LuChevronLeft } from "react-icons/lu";
import Button from "@/components/ui/Button";
import { useCommonPanel } from "@/panels/useCommonPanel";
import useModals from "@/panels/useModals";

interface Props {
    titulo: string
    /** Enlace al otro documento legal, en el pie. */
    otro: { to: string; texto: string }
    children: ReactNode
}

const contacto = "desarrollosoftware.fcqi@uabc.edu.mx";
const link = "text-brand-text underline underline-offset-2";

// Estilo del texto legal, en un solo sitio para las dos páginas: así su HTML semántico (h2, p, listas) no lleva
// clases. Solo hijos directos (>), para no pisar los componentes (LegalHeader, LegalTable, LegalNotice).
const prose = `
    text-left text-ink sm:text-justify
    [&>h2]:mt-4 [&>h2]:scroll-mt-4 [&>h2]:text-left [&>h2]:text-lg [&>h2]:font-bold [&>h2]:leading-snug sm:[&>h2]:text-[19.5px]
    [&>p]:text-caption [&>p]:leading-[2]
    [&>ul]:list-disc [&>ol]:list-decimal [&>ul]:pl-5 [&>ol]:pl-5
    [&_li]:text-caption [&_li]:leading-[2]
    [&_a]:text-brand-text [&_a]:underline [&_a]:underline-offset-2
`;

// "49. Extras - Términos y condiciones": el texto en un panel de vidrio sobre la captura del mapa.
// La página entera se desplaza para que funcionen Ctrl+F, los #anclas y la impresión.
// Páginas públicas: no requieren sesión.
export default function LegalLayout({ titulo, otro, children }: Props) {
    const { closePanel } = useCommonPanel();
    const { closeModal } = useModals();

    // Como en AuthPage: al volver con "Atrás" desde el mapa, un panel o modal abierto quedaría encima del documento.
    // closePanel pasa por el guard de salida de los borradores.
    useEffect(() => {
        closeModal();
        closePanel();
    }, [closeModal, closePanel]);

    useEffect(() => {
        const previo = document.title;
        document.title = `${titulo} · CimAlert`;
        return () => { document.title = previo; };
    }, [titulo]);

    return (
        <div className="relative min-h-screen w-full font-ui">
            <img src="/auth/Fondo_Terminos-AvisoLegal.webp" alt="" aria-hidden className="pointer-events-none fixed inset-0 size-full object-cover print:hidden" />

            <div className="relative flex flex-col items-center gap-4 p-4 sm:px-8 sm:py-6">
                {/* xl: fijo a la izquierda, fuera del panel; antes no cabe al lado y va encima. */}
                <Button to="/" title="Volver a CimAlert" icon={<LuChevronLeft />} className="self-start shadow-raised xl:fixed xl:left-5 xl:top-6 xl:z-10 print:hidden" />

                <main className="w-full max-w-211.75 rounded-[20px] border border-glass-line bg-glass px-4 py-5 shadow-glass backdrop-blur-glass sm:rounded-[28px] sm:px-8 sm:py-6 print:max-w-none print:border-0 print:p-0 print:shadow-none">
                    <article className={prose}>{children}</article>
                    <footer className="mt-8 flex flex-wrap gap-x-6 gap-y-1 border-t border-line pt-4 text-caption text-ink-secondary">
                        <span>Contacto: <a href={`mailto:${contacto}`} className={`${link} wrap-anywhere`}>{contacto}</a></span>
                        <Link to={otro.to} className={`${link} print:hidden`}>{otro.texto}</Link>
                    </footer>
                </main>
            </div>
        </div>
    );
}
