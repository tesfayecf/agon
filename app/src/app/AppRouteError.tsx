import type { ReactElement } from "react";
import { isRouteErrorResponse, useRouteError } from "react-router-dom";
import { BrandMark } from "../shared/components/Brand";

export const AppRouteError = (): ReactElement => {
    const error = useRouteError();
    const message = isRouteErrorResponse(error)
        ? `The page failed with ${error.status} ${error.statusText}.`
        : "Something broke while loading it. Reload to try again.";

    return (
        <main className="brand-notice" style={{ padding: "3rem", maxWidth: "40rem", margin: "0 auto" }}>
            <BrandMark />
            <h1 className="page-header__title">This page did not finish</h1>
            <p>{message}</p>
            <a href="/" className="btn btn-primary">
                Back to the dashboard
            </a>
        </main>
    );
};
