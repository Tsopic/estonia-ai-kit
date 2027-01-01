import { readCard, company } from '../annual/register.js';
import { RIKApiClient } from '../clients/rik-client.js';
import { RIKOpenDataClient } from '../clients/rik-open-data-client.js';
import { CompanySearchParams } from '../types/index.js';

export class CompanyHandlers {
  private client: RIKApiClient | RIKOpenDataClient;

  constructor(client: RIKApiClient | RIKOpenDataClient) {
    this.client = client;
  }

  async searchCompany(params: CompanySearchParams) {
    const results = await this.client.searchCompanies(params);
    return {
      success: true,
      count: results.length,
      results,
    };
  }

  async getCompanyDetails(registryCode: string) {
    const details = await this.client.getCompanyDetails(registryCode);
    return {
      success: true,
      data: details,
    };
  }

  async getCompanyExtract(registryCode: string, language: 'et' | 'en' = 'en') {
    if ('getCompanyExtractUrl' in this.client) {
      const extractUrl = this.client.getCompanyExtractUrl(registryCode, language);
      return {
        registry_code: registryCode,
        extract_url: extractUrl,
        language,
        note: 'Visit the URL to download the official registry card PDF',
      };
    } else {
      return {
        registry_code: registryCode,
        extract_url: `https://ariregister.rik.ee/${language === 'et' ? 'est' : 'eng'}/company/${registryCode}/registry_card`,
        language,
        note: 'Visit the URL to download the official registry card PDF',
      };
    }
  }

  async getAnnualReports(registryCode: string) {
    if (!company.safeParse(registryCode).success) throw new Error('Invalid registry code');
    const card = await readCard(registryCode);
    return {
      success: true,
      registry_code: registryCode,
      count: card.reports.length,
      source: card.source,
      checkedAt: card.checkedAt,
      reports: card.reports.map(row => ({
        ...row,
        year: Number(row.end.slice(0, 4)),
        submitted_date: row.submittedOn,
        status: row.state,
      })),
    };
  }

  async checkTaxDebt(registryCode: string) {
    if ('checkTaxDebt' in this.client) {
      const hasTaxDebt = await this.client.checkTaxDebt(registryCode);
      return {
        registry_code: registryCode,
        has_tax_debt: hasTaxDebt,
        checked_at: new Date().toISOString(),
      };
    } else {
      return {
        registry_code: registryCode,
        message:
          'Tax debt information is not available in open data. This requires EMTA authentication.',
        checked_at: new Date().toISOString(),
      };
    }
  }

  async getBoardMembers(registryCode: string) {
    const members = await this.client.getBoardMembers(registryCode);
    return {
      success: true,
      registry_code: registryCode,
      count: members.length,
      members,
    };
  }

  async searchByPerson(name?: string, personalCode?: string) {
    const results = await this.client.searchByPerson(name, personalCode);
    return {
      success: true,
      search_criteria: { name, personalCode },
      count: results.length,
      results,
    };
  }
}
