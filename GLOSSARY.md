# Liquida

Liquida turns a company's sales files into the commission each seller is paid for a month.

## Language

### Closing a month

**Period**:
One calendar month of a workspace's sales, open until it is closed. A closed period never changes.
_Avoid_: Cycle, month-end

**Statement**:
What one **Rep** is paid for one **Period**, line by line. It is a draft while the period is open and final once it closes.
_Avoid_: Payslip, report, liquidation

**Stale**:
Said of an open **Period** whose **Statements** differ from what calculating it now would give. A stale period can't be closed.
_Avoid_: Dirty, out of sync

**Previous period**:
The latest earlier **Period** that has **Statements**, skipping empty months. An open period is compared with the same days of it, a closed one with the full month.
_Avoid_: Last month

**Adjustment**:
An amount added to or taken from a **Rep**'s **Statement** by hand, with a reason. It is how an **Out-of-month sale** gets paid.
_Avoid_: Bonus, correction

### Sales

**Rep**:
A seller who is paid commission, identified in sales files by a code.
_Avoid_: Seller, agent, user

**Import**:
One file of sales or transfers taken into one **Period**.
_Avoid_: Upload, load

**Out-of-month sale**:
A sale or transfer in an **Import** dated outside the month of its **Period**. It is counted and left out.
_Avoid_: Late sale, stray sale

**Same name**:
Two spellings of a **Rep** code, category or payment method that differ only by capitals, accents or surrounding spaces. An exact spelling wins over one that is merely the same name.
_Avoid_: Fuzzy match, alias
