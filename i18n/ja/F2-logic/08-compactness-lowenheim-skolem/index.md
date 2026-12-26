---
title: コンパクト性とレーヴェンハイム・スコレムの定理
---

第 7 章では、それぞれの一貫した理論にはモデルがあることが証明されました。この章では、理論のモデルがどのようなものかを尋ね、その答えは、一次論理で何が言えるか、何が言えないかを示します。 2 つのツールでほとんどの答えが得られます。コンパクト性定理によれば、一連の文には、その有限部分のそれぞれにモデルがあるとすぐにモデルが存在します。レーヴェンハイムとスコレムの定理によれば、無限モデルを含む理論には多くの無限サイズのモデルが存在します。

最初の例はその方法を示しています。自然数で真となるすべての文を取り出し、新しい定数 $c$ を追加し、文 $c > 0$、$c > 1$、$c > 2$ などを追加します。このセットの各有限部分にはモデル (自然数) があり、$c$ はその部分に名前が付けられている有限個の数よりも大きい数です。コンパクトさにより、セット全体にモデルが含まれています。このモデルでは、$c$ は各数値 $0, 1, 2, \dots$ より大きいため、このモデルは自然数ではありません。しかし、それは自然数が満たす各文を満たします。 @fig:lsk-opening に写真が表示されます。

::: figure fig:lsk-opening {fig=f2-lsk-opening width=0.95}
$\mathbb{N}$ のすべての文が true で、もう 1 つの要素が含まれるモデル。数字 $\bar{0}, \bar{1}, \bar{2}, \dots$ の値は、左側の $\mathbb{N}$ のコピーを形成します。要素 $c$ はそれらすべての上にあります。 $\{\bar{0} < c, \bar{1} < c, \bar{2} < c\}$ などの理論の各有限部分には、$\mathbb{N}$ と $c = 3$ のモデルがあり、コンパクトさにより、すべての部分のモデルが一度に得られます。
:::

@sec:lsk-compactness は完全性定理からコンパクト性を証明し、@sec:lsk-uses はそれを適用します。 @sec:lsk-ultraproducts は、導出を使用しない 2 番目の証明を提供します。つまり、どの文が当てはまるかを決定するために第 2 章の限外フィルターを使用して、有限部分のモデルから集合全体のモデルを構築します。 @sec:lsk-elementary は、2 つの構造をそれらが満たす式によって比較します。 @sec:lsk-downward と @sec:lsk-upward は、レーヴェンハイムとスコレムの 2 つの定理を証明し、@sec:lsk-limits は、一次論理では言えないことをリストします。

## 目標

この章を終えると、次のことができるようになります。

- コンパクト性定理を述べ、それを完全性定理から証明する。
- コンパクトさを利用して、無限モデル、大きな特性のモデルから特性 $0$ のモデル、および無限要素を含む算術モデルを構築します。
- Ultraproduct を定義し、Łoś の定理を証明し、それを使用して再度コンパクト性を証明します。
- 基本的等価性、基本的な部分構造、および基本的な埋め込みを定義し、タルスキー・ヴォート検定を適用します。
- スコレム関数を使用して下向きのレーベンハイム・スコレム定理を証明し、スコレムのパラドックスを説明します。
- 新しい定数とコンパクトさで上向きのレーベンハイム・スコレム定理を証明します。
- 有限性、整序性、自然数の構造は一次文では表現できないことを示します。

## 前提条件

第 7 章: モデル存在定理と完全性定理 (@thm:henk-model-existence、@thm:henk-completeness、@cor:henk-countable-model)、および @prop:henk-any-language の任意のサイズの言語が必要です。第6章からは@cor:fnd-consistent-if-modelが必要になります。第 5 章からは、構造、満足度、モデル (@def:fol-structure、@def:fol-satisfaction、@thm:fol-coincidence、@def:fol-model、@prop:fol-at-least-n)、部分構造と同型 (@def:fol-substructure、@prop:fol-substructure-qf、@def:fol-isomorphism、@thm:fol-isomorphism-invariance) が必要になります。第 2 章からは、フィルターと限外フィルター (@def:bool-filter、@def:bool-ultrafilter、@prop:bool-ultrafilter-char) および限外フィルター補題 (@thm:bool-ultrafilter-lemma) が必要になります。 F1 からは、[[countable-set|countable set]] とその和集合 (@prop:card-product-countable、@prop:card-countable-union)、およびサイズの比較 (@def:card-at-most) が必要になります。
