import { Resolver, Query, Mutation, Args, Context, ResolveField, Parent, ID } from '@nestjs/graphql';
import { UseGuards } from '@nestjs/common';
import { PrismaService } from '../prisma/prisma.service';
import { JwtAuthGuard } from '../auth/jwt-auth.guard';
import { ObjectType, Field, Int, ID as GraphQLID, InputType } from '@nestjs/graphql';

@ObjectType()
export class UserType {
  @Field(() => GraphQLID) id: number;
  @Field() name: string;
  @Field() email: string;
}

@ObjectType()
export class EventType {
  @Field(() => GraphQLID) id: number;
  @Field() title: string;
  @Field({ nullable: true }) description?: string;
  @Field() category: string;
  @Field() city: string;
  @Field() date: string;
  @Field(() => Int) maxParticipants: number;
  
  @Field(() => [UserType], { nullable: true })
  participants?: UserType[];
}

@InputType()
export class CreateUserInput {
  @Field() name: string;
  @Field() email: string;
  @Field() password: string;
}

@Resolver(() => EventType)
export class EventsResolver {
  constructor(private prisma: PrismaService) {}

  @Query(() => [EventType])
  async events() {
    return this.prisma.event.findMany();
  }

  @Query(() => EventType, { nullable: true })
  async event(@Args('id', { type: () => GraphQLID }) id: string) {
    return this.prisma.event.findUnique({ where: { id: parseInt(id) } });
  }

  @ResolveField(() => [UserType])
  async participants(@Parent() event: EventType) {
    const records = await this.prisma.participation.findMany({
      where: { eventId: event.id },
      include: { user: true }
    });
    return records.map(r => r.user);
  }

  @UseGuards(JwtAuthGuard)
  @Mutation(() => EventType)
  async joinEvent(
    @Args('eventId', { type: () => GraphQLID }) eventId: string,
    @Context() ctx: any
  ) {
    const userId = ctx.req.user.userId;
    await this.prisma.participation.create({
      data: { userId, eventId: parseInt(eventId) }
    });
    return this.prisma.event.findUnique({ where: { id: parseInt(eventId) } });
  }

  @UseGuards(JwtAuthGuard)
  @Mutation(() => Boolean)
  async leaveEvent(
    @Args('eventId', { type: () => GraphQLID }) eventId: string,
    @Context() ctx: any
  ) {
    const userId = ctx.req.user.userId;
    await this.prisma.participation.deleteMany({
      where: { userId, eventId: parseInt(eventId) }
    });
    return true;
  }

  @UseGuards(JwtAuthGuard)
  @Query(() => [EventType])
  async myEvents(@Context() ctx: any) {
    const userId = ctx.req.user.userId;
    const records = await this.prisma.participation.findMany({
      where: { userId },
      include: { event: true }
    });
    return records.map(r => r.event);
  }

  @Mutation(() => UserType)
  async createUser(@Args('input') input: CreateUserInput) {
    const bcrypt = require('bcryptjs');
    const hashedPassword = await bcrypt.hash(input.password, 10);
    return this.prisma.user.create({
      data: { ...input, password: hashedPassword }
    });
  }
}
