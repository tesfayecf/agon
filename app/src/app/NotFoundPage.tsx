import type { ReactElement } from "react";
import { Link } from "react-router-dom";
import { BrandMark } from "../shared/components/Brand";

export const NotFoundPage = (): ReactElement => {
    return (
        <section className="brand-notice">
            <BrandMark />
            <h1 className="page-header__title">You’re off course</h1>
            <p>There is no page at this address.</p>
            <Link to="/" className="btn btn-primary">
                Back to the dashboard
            </Link>
        </section>
    );
};
