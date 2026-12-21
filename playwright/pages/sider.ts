import { Page } from "@playwright/test";

import { TestAppConfig, Urler } from "../config/environment";
import { Sprak } from "../config/sprak";
import { AppPom } from "./apps/app";
import { ArbeidsflateAktorerPom } from "./arbeidsflate/aktorer";
import { ArbeidsflateForsidePom } from "./arbeidsflate/forside";
import { ArbeidsflateProfilPom } from "./arbeidsflate/profil";
import { AktorvelgerPom } from "./felles/aktorvelger";
import { InnloggingPom } from "./felles/innlogging";
import { MenyPom } from "./felles/meny";
import { InfoportalForsidePom } from "./infoportal/forside";
import { TilgangsstyringForsidePom } from "./tilgangsstyring/forside";

/** Det page objectene trenger å vite om miljøet og språket. */
export type SideOppsett = {
    urler: Urler;
    mockporten: boolean;
    testAppConfig: TestAppConfig;
    sprak: Sprak;
};

/** Page objectene for én nettleserside, med de samme navnene som fixturene har. */
export type Sider = {
    innlogging: InnloggingPom;
    aktorvelger: AktorvelgerPom;
    meny: MenyPom;
    app: AppPom;
    arbeidsflate: ArbeidsflateForsidePom;
    arbeidsflateProfil: ArbeidsflateProfilPom;
    arbeidsflateAktorer: ArbeidsflateAktorerPom;
    tilgangsstyring: TilgangsstyringForsidePom;
    infoportal: InfoportalForsidePom;
};

/**
 * Alle page objectene for `page` på én gang, for der det ikke er fixturene som lager dem:
 * en ekstra nettleserøkt i `nySesjon` og scenariene i ../cucumber.
 */
export function lagSider(page: Page, { urler, mockporten, testAppConfig, sprak }: SideOppsett): Sider {
    return {
        innlogging: new InnloggingPom(page, urler, mockporten, sprak),
        aktorvelger: new AktorvelgerPom(page, sprak),
        meny: new MenyPom(page),
        app: new AppPom(page, urler.apps, testAppConfig, sprak),
        arbeidsflate: new ArbeidsflateForsidePom(page, urler.arbeidsflate, sprak),
        arbeidsflateProfil: new ArbeidsflateProfilPom(page, urler.arbeidsflate, sprak),
        arbeidsflateAktorer: new ArbeidsflateAktorerPom(page, urler.arbeidsflate, sprak),
        tilgangsstyring: new TilgangsstyringForsidePom(page, urler.tilgangsstyring, sprak),
        infoportal: new InfoportalForsidePom(page, urler.infoportal, sprak),
    };
}
