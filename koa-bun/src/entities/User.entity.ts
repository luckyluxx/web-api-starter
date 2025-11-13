import { Entity, PrimaryGeneratedColumn, Column } from "typeorm"

@Entity()
export class USER {
    @PrimaryGeneratedColumn('uuid')
    id: string

    @Column()
    firstName: string

    @Column()
    lastName: string

    @Column()
    isActive: boolean
}