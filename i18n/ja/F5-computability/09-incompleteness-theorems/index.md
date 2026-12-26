---
title: 「ゲーデルの不完全性定理」
---

F2 は、それ自体について語る文である対角補題を使用して不完全性定理を証明しました。この章では、停止問題からそれらを再度証明します。停止セット $K$ は c.e.です。そして決められない。 A.E. set は $\Sigma_1$ 式によって定義され、$\mathsf{Q}$ はそれぞれの真の $\Sigma_1$ 文を証明します。したがって、c.e.との一貫した理論は次のとおりです。すべての文を決定する公理は、$K$ を決定します。 @fig:ginc-opening は 2 つのルートを並べて設定します。

::: figure fig:ginc-opening {fig=f5-ginc-opening width=1.0}
不完全になるまでの 2 つのルート。 F2 は、$\beta$ 関数、表現可能性、および対角補題を通過して、「私は証明可能ではありません」という文を生成します。この章では、c.e.の $\Sigma_1$ 定義について説明します。第 8 章の分離不可能な集合に対する集合と $\Sigma_1$ 完全性。どちらも第 1 定理のロッサー形式で終わります。
:::

同じツールは F2 で述べられた表現可能性定理を証明し、算術、整数、有理数には決定不可能な理論があることを示します。彼らはまた、確率に関するレーブの定理と、$\mathsf{PA}$ の非標準モデルは計算できないというテネンバウムの定理も示します。

Go パッケージ `examples/F5/arith` は、登録プログラムをそのグラフの $\Sigma_1$ 式に変換し、実行から証人を構築してチェックし、小さな $\Sigma_1$ 文の証人を検索して、ロッサーのレースを実行します。

## 目標

この章を終えると、次のことができるようになります。

- $\Sigma_1$ 式を定義し、$\mathsf{Q}$ がすべての真の $\Sigma_1$ 文を証明することを証明します。
- 登録プログラムの実行を $\Sigma_1$ 式として記述し、c.e. が正しいことを証明します。セットは $\Sigma_1$ セットです。
- すべての計算可能な関数が $\mathsf{Q}$ で表現できることを証明します。
- 帰納的に分離不可能な集合からロッサー形式の第一不完全性定理を導出し、算術の真理が c.e. ではないことを示します。
- $\mathsf{Q}$ が本質的に決定不可能であることを示し、解釈によって他の理論にも決定不可能性を持ち込む。
- 導出可能条件からレーブの定理と第 2 定理を導出する。
- $\mathsf{PA}$ の非標準モデルには計算可能な加算がないことを証明します。

## 前提条件

F2 からは、有界式 (@def:pa-delta-zero、@prop:pa-delta-zero-absolute)、$\mathsf{Q}$ および $\mathsf{PA}$ (@def:pa-robinson、@prop:pa-numerals)、オーバースピル (@thm:pa-overspill)、ゲーデルの $\beta$ 関数 (@def:inc-beta、@thm:inc-beta)、$\mathsf{Q}$ での表現が必要です。 (@def:inc-representable)、対角補題 (@thm:inc-diagonal)、確率述語 (@def:inc-provability-predicate)、および解釈 (@def:dfn-interpretation)。第 6 章以降は、$K$ (@def:halt-halting-set) とユニバーサル プログラム (@alg:halt-universal) が必要になります。第 8 章からは c.e. が必要になります。集合 (@def:cenum-ce)、補定理 (@thm:cenum-complement)、理論 (@thm:cenum-theories、@prop:cenum-complete-decidable)、および分離不可能な集合 (@thm:cenum-inseparable)。
