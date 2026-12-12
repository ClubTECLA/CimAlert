import SearchField from '@/components/ui/SearchField';
import ColSection from '@/components/layout/ColSection';
import { ListTile, OptionList } from '@/components/ui/OptionsList';
import { useCommonPanel } from '@/panels/useCommonPanel';
import { LuBookOpen, LuPentagon, LuTriangleAlert, LuTent } from 'react-icons/lu';


export default function HelpAndGuidesView() {
    const { openPanel } = useCommonPanel();

    const GuiasItems = [
        {
            tileName: "Guía de Riesgo",
            icon: <LuBookOpen/>,
            onClick: () => openPanel("Guia de riesgo"),
        },
        {
            tileName: "Guía de área seleccionada",
            icon: <LuPentagon/>,
            onClick: () => openPanel("Guia de area seleccionada"),
        },
        {
            tileName: "Guía de Incidentes",
            icon: <LuTriangleAlert/>,
            onClick: () => openPanel("Guia de incidentes"),
        },
        {
            tileName: "Guía de Centros",
            icon: <LuTent/>,
            onClick: () => openPanel("Guia de centros"),
        }
    ]

    return (
        <ColSection
            arrangementSubsections="toDown"
            title="Ayuda y guías"
            subtitle="Respuestas rápidas para el equipo"
            footerElement="CimAlert · consola v1.0 · sep 2026"
        >
            <SearchField
                format='col'
                placeholder='Buscar en la ayuda'
            />
            <OptionList
                format='col'
                title='Guias'
            >
                {GuiasItems.map((item, index) => (
                    <ListTile
                        key={index}
                        tileName={item.tileName}
                        onClick={item.onClick}
                        icon={item.icon}
                    />
                ))}
            </OptionList>
        </ColSection>
    );
}
