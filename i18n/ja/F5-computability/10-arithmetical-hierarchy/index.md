---
title: 「算術階層」
---

第 9 章では、c.e. がセットは、有界式の前の $\exists$ の 1 つのブロックによって定義されます。全体セット $\mathrm{Tot}$ には $\forall \exists$ が必要です。この章では、交互をカウントし、セットをレベル $\Sigma_n$ および $\Pi_n$ に分類します。 2 番目のスケールは、オラクル マシンに必要なジャンプをカウントし、ポストの定理は 2 つのスケールが一致することを示しています。

::: figure fig:ahier-opening {fig=f5-ahier-opening width=1.0}
算術階層。レベル $n$ は左側に $\Sigma_n$、右側に $\Pi_n$ を保持し、両方のセットである $\Delta_n$ がそれらの下にあります。各クラスからそのクラスを含むクラスまで線が伸びます。 $K$ は $\Sigma_1$ に、$\mathrm{Tot}$ は $\Pi_2$ に、$\mathrm{Fin}$ は $\Sigma_2$ に、$\mathrm{Cof}$ は $\Sigma_3$ に位置します。
:::

極限補題は $\Delta_2$ セットを推測によって記述しており、$\mathfrak{N}$ の真実はすべてのレベルの上にあります。 Go パッケージは `examples/F5/hier` です。

## 目標

この章を終えると、次のことができるようになります。

- $\Sigma_n$、$\Pi_n$、および $\Delta_n$ 関係を定義し、それらの閉包特性を証明します。
- $\mathrm{Tot}$、$\mathrm{Fin}$、および $\mathrm{Cof}$ を階層に配置し、$\mathrm{Tot}$ と $\mathrm{Fin}$ が完全であることを証明します。
- オラクルマシン、チューリング還元性、ジャンプを定義する。
- ポストの定理を証明し、階層が適切であることを導き出します。
- 極限補題を証明します。
- 真理は算術ではないことを示します。

## 前提条件

F2 から: 有界公式 (@def:pa-delta-zero)、プレネックス形式 (@thm:fol-prenex)、定義可能な集合 (@def:dfn-definable)、およびタルスキーの定理 (@thm:inc-tarski)。第 1 章から第 6 章まで: ペアリング (@alg:rgm-pair)、クLeanの述語 $T$ (@def:murec-t-predicate)、および s-m-n 定理 (@thm:halt-smn)。第 7 章から第 9 章まで: 削減 (@def:rice-many-one)、c.e.セット (@thm:cenum-equivalent-forms) と $\Sigma_1$ セット (@thm:ginc-ce-sigma-one)。
