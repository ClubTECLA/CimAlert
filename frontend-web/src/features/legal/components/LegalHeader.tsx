interface LegalHeaderProps {
    titulo: string
    organizacion: string
    subtitulo: string
}

// "Titulo": nombre del documento, quién lo emite y a qué aplica.
export default function LegalHeader({ titulo, organizacion, subtitulo }: LegalHeaderProps) {
    return (
        <header className="mb-4 flex flex-col gap-2 text-left font-bold text-ink">
            <h1 className="text-[28px] leading-tight sm:text-[40px] sm:leading-[43px]">{titulo}</h1>
            <p className="text-sm sm:text-base">{organizacion}</p>
            <p className="text-sm sm:text-body">{subtitulo}</p>
        </header>
    );
}
