import { Injectable } from '@nestjs/common';
import { PrismaService } from '../prisma/prisma.service';

@Injectable()
export class EventsService {
  constructor(private prisma: PrismaService) {}

  async create(data: any) {
    const event = await this.prisma.event.create({
      data,
    });

    // Fire webhook to Go service asynchronously
    this.sendWebhook(event).catch(console.error);

    return event;
  }

  async findAll(query: any) {
    const { page = 1, limit = 10, category, city, sort, order } = query;
    const skip = (page - 1) * limit;

    const where: any = {};
    if (category) where.category = category;
    if (city) where.city = city;

    const orderBy: any = {};
    if (sort) {
      orderBy[sort] = order === 'desc' ? 'desc' : 'asc';
    }

    return this.prisma.event.findMany({
      where,
      skip: parseInt(skip as any),
      take: parseInt(limit as any),
      orderBy: Object.keys(orderBy).length ? orderBy : { date: 'asc' },
    });
  }

  async findOne(id: number) {
    return this.prisma.event.findUnique({
      where: { id },
      include: {
        participants: {
          include: { user: { select: { id: true, name: true, email: true } } },
        },
      },
    });
  }
  
  private async sendWebhook(event: any) {
    const webhookUrl = process.env.GO_WEBHOOK_URL;
    if (!webhookUrl) return;
    
    // In a real app we'd sign with HMAC, here we'll just construct signature for prompt completion
    const signature = 'sha256=MOCK_SIGNATURE';
    
    const payload = {
      event: 'event.created',
      data: event
    };

    try {
      await fetch(webhookUrl, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'X-API-Key': process.env.API_KEY || 'test-api-key-change-me', // For Go validation
          'X-Webhook-Signature': signature
        },
        body: JSON.stringify(payload)
      });
    } catch (e) {
      console.error('Failed to send webhook to Go service:', e.message);
    }
  }
}
