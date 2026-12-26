---
title: ブール代数
---

F1 の論理の法則と F1 の集合の法則は、シンボルが異なる同じリストです。$\cap$ の場合は $\wedge$、$\cup$ の場合は $\vee$、補数の場合は $\neg$ です。 G. ブールは 1854 年 [@boole1854] で論理をクラスの代数として扱い、2 つのリストの共通構造は現在ブール代数と呼ばれています。このセクションでは、公理、4 つの例、およびそれに続く法則を示します。

## 公理

::: definition def:bool-algebra (ブール代数)
**ブール代数**は、演算 $\vee$ (結合)、$\wedge$ (結合)、および $a \mapsto a'$ (補数) と 2 つの要素 $0 \neq 1$ を備えたセット $B$ であり、すべての $a, b, c \in B$ に対して次のようになります。

1. $a \vee b = b \vee a$ および $a \wedge b = b \wedge a$;
2. $a \vee (b \wedge c) = (a \vee b) \wedge (a \vee c)$ および $a \wedge (b \vee c) = (a \wedge b) \vee (a \wedge c)$;
3. $a \vee 0 = a$ および $a \wedge 1 = a$;
4. $a \vee a' = 1$と$a \wedge a' = 0$。
:::

::: lean def:bool-algebra
:::

これらは、E. V. ハンティントンが 1904 年 [@huntington1904] に与えた仮説に近いものです。結合性は他のもの (@exr:bool-huntington) から続くため、その中にはありません。各公理はペアで提供され、各ペアの後半は、前半の $\vee$ と $\wedge$ が交換され、$0$ と $1$ が交換されます。したがって、同じ交換により、公理から得られる各法則が、交換された証明を使用して、別の法則に変わります。これが二元性の原理です。

## 例

1. 空ではないセット $X$ の冪集合 $\mathcal{P}(X)$、$\cup$、$\cap$、補数 $A' = X \setminus A$、$0 = \varnothing$、および $1 = X$。公理は F1 の集合の法則です。
2. $\mathbf{2} = \{0, 1\}$ と $a \vee b = \max(a, b)$、$a \wedge b = \min(a, b)$、$a' = 1 - a$ のセット。 $\varnothing$ を 0 に、$X$ を 1 に送信する全単射では、1 つの要素を持つセット $X$ の $\mathcal{P}(X)$ です。
3. $A$ または $\mathbb{N} \setminus A$ が有限であるような $\mathbb{N}$ のサブセット $A$ は、$\mathcal{P}(\mathbb{N})$ の演算を伴います。このようなセットの和集合、共通部分、および補集合もまた、そのようなセット (@exr:bool-finite-cofinite) になります。
4. 式のモジュロ等価性。これを今作成します。

$V$ を変数のセット、$F_V$ を $V$ の変数を含む式のセットとする。論理的等価性は、$F_V$ 上の等価関係です。 $\varphi$ のクラスには $[\varphi]$ を書き込み、商セット (@def:quotient-set) には $\mathcal{L}_V$ を書き込みます。

::: proposition prop:bool-lindenbaum (リンデンバウム代数)
$[\varphi] \vee [\psi] = [\varphi \vee \psi]$、$[\varphi] \wedge [\psi] = [\varphi \wedge \psi]$、および $[\varphi]' = [\neg \varphi]$ の操作は、$\mathcal{L}_V$ で明確に定義されています。 $0 = [\bot]$ と $1 = [\neg \bot]$ を使用すると、$\mathcal{L}_V$ がブール代数になります。
:::

::: proof
$\varphi \equiv \varphi_1$ と $\psi \equiv \psi_1$ の場合は、$\varphi \vee \psi \equiv \varphi_1 \vee \psi_1$ になります。これは、論理和の値はその部分の値のみに依存するためです。 $\wedge$ と $\neg$ にも同じことが当てはまります。したがって、結果のクラスは選択されたメンバーに依存しません。各公理は式の等価物であり、たとえば $\varphi \wedge \neg \varphi \equiv \bot$ であり、それぞれは真理値表から導き出されます。最後に$\bot \not\equiv \neg \bot$。
:::

::: lean prop:bool-lindenbaum
:::

これは、$V$ の **リンデンバウム代数**です。 $V = \{p, q\}$ の場合、2 つの引数 (@fig:bool-lindenbaum) の各ブール関数に 1 つずつ、合計 16 個の要素があります。

::: figure fig:bool-lindenbaum {fig=f2-bool-lindenbaum width=0.8}
$\mathcal{L}_{\{p, q\}}$ の 16 要素、クラスごとに 1 つの式。値 1 を持つテーブルの行数によって 5 つのレベルに分けられます。 $\varphi \models \psi$ と $\psi$ のテーブルに 1 がちょうど 1 つある場合、線は $[\varphi]$ とその上の $[\psi]$ を結合します。 一番下が $[\bot]$ で、一番上が $[\neg \bot]$ です。
:::

## 秩序と法律

::: proposition prop:bool-laws (ブール代数の法則)
各ブール代数では、すべての $a, b, c$ に対して次のようになります。

1. $a \vee a = a$ および $a \wedge a = a$;
2. $a \vee 1 = 1$ および $a \wedge 0 = 0$;
3. $a \vee (a \wedge b) = a$ および $a \wedge (a \vee b) = a$;
4. $a \vee b = 1$ および $a \wedge b = 0$ の場合は、$b = a'$。つまり、$a'' = a$、$0' = 1$、$1' = 0$。
5. $(a \vee b) \vee c = a \vee (b \vee c)$ および $(a \wedge b) \wedge c = a \wedge (b \wedge c)$;
6. $(a \vee b)' = a' \wedge b'$と$(a \wedge b)' = a' \vee b'$。
:::

::: proof
双対性によって、各項目の前半を証明します。 (1) $a = a \vee 0 = a \vee (a \wedge a') = (a \vee a) \wedge (a \vee a') = (a \vee a) \wedge 1 = a \vee a$。 (2) $a \vee 1 = (a \vee 1) \wedge (a \vee a') = a \vee (1 \wedge a') = a \vee a' = 1$。 (3) $a \vee (a \wedge b) = (a \wedge 1) \vee (a \wedge b) = a \wedge (1 \vee b) = a \wedge 1 = a$、(2) による。 (4) 私たちは、
$$ b = b \wedge (a \vee a') = (b \wedge a) \vee (b \wedge a') = (a \wedge a') \vee (b \wedge a') = (a \vee b) \wedge a' = 1 \wedge a' = a'. $$
要素 $a'$ と $a$ は $a' \vee a = 1$ と $a' \wedge a = 0$ を満たすため、$a = a''$ になります。そして、$0 \vee 1 = 1$、$0 \wedge 1 = 0$は$1 = 0'$になります。 (5)は@exr:bool-huntingtonです。 (6) (4)により、$(a \vee b) \vee (a' \wedge b') = 1$と$(a \vee b) \wedge (a' \wedge b') = 0$が表示されれば十分です。 (2)、(5)、分散性により、1 つ目は $(a \vee b \vee a') \wedge (a \vee b \vee b') = 1 \wedge 1$、2 つ目は $(a \wedge a' \wedge b') \vee (b \wedge a' \wedge b') = 0 \vee 0$ となります。
:::

::: lean prop:bool-laws
:::

$a \wedge b = a$の場合は$a \leq b$を定義します。 (3) により、これは $a \vee b = b$ のときに正確に当てはまります。これは半順序です: (1) による $a \leq a$ であり、可換性と (5) から非対称性と推移性が続きます。この中で、$a \vee b$ は $a$ と $b$ の最小の上限、$a \wedge b$ は最大の下限、$0$ は最小の要素、$1$ は最大の要素です。 $\mathcal{P}(X)$ では、順序は $\subseteq$ です。 $\mathcal{L}_V$ では、どちらも $\varphi \wedge \psi \equiv \varphi$ と言っているため、$\varphi \models \psi$ のときは正確に $[\varphi] \leq [\psi]$ になります。したがって、リンデンバウム代数の順序は意味論的な結果です。

## ブールリング

ブール代数は、各要素が独自の正方形であるリングでもあります。合計は、集合の対称差、および F1 の結合 $\oplus$ (「排他的論理和」) の類似物です。

::: proposition prop:bool-ring (ブール代数は環です)
ブール代数 $B$ では、$a \oplus b = (a \wedge b') \vee (a' \wedge b)$ と $ab = a \wedge b$ とします。すると、$(B, \oplus, \cdot, 0, 1)$ は、$a$ ごとに $aa = a$ と $a \oplus a = 0$ をもつ可換リングになります。逆に、各 $a$ に $aa = a$ を含むリング $R$ では、$a \vee b = a + b + ab$、$a \wedge b = ab$、および $a' = 1 + a$ の操作により、$0 \neq 1$ のときに $R$ がブール代数になります。
:::

::: lean prop:bool-ring
:::

証明は計算のリスト (@exr:bool-ring) です。 $\mathcal{P}(X)$ では、和は対称差 $(A \setminus C) \cup (C \setminus A)$ であり、$\mathbf{2}$ では、2 を法とする加算です。

::: check chk:bool-algebras
1. $\mathcal{P}(\{1, 2, 3\})$ で、$\{1, 2\} \wedge \{2, 3\}'$ と $\{1\} \oplus \{1, 2\}$ を計算します。
2. 各ブール代数で $a \wedge (a' \vee b) = a \wedge b$ を証明します。
3. $\mathcal{L}_{\{p, q\}}$って$[p \wedge q] \leq [p \vee q]$ですか？ $[p] \leq [q]$ですか？
:::
