---
title: 「チャーチ・ロッサーの定理」
---

2 つの冗長性を持つ用語は 2 つの方法で短縮できます。 2 つの異なる正規形で終わる可能性がある場合、項の値は 1 つではなくなります。このセクションでは、それらができないことを証明します。

::: theorem thm:lcalc-church-rosser (Church-Rosser theorem) {lean="none: the proof needs parallel reduction, and it is long"}
$M \twoheadrightarrow_\beta N_1$ と $M \twoheadrightarrow_\beta N_2$ の場合、$P$ と $N_1 \twoheadrightarrow_\beta P$ および $N_2 \twoheadrightarrow_\beta P$ という用語があります。
:::

**チャーチ・ロッサーの定理**は、β還元の合流とも呼ばれます。 1 つのステップでひし形 $N_1 \to_\beta P$ と $N_2 \to_\beta P$ を閉じた場合、ひし形は 2 つの縮小を並べて並べます。ただし、1 つのステップで redex をコピーでき、その後、反対側に到達するには 2 つのステップが必要になります (@fig:lcalc-diamond、左)。 Tait と Martin-Löf によるこの治療法は、コピーを一緒に収縮させます。

*並列リダクション* $M \Rightarrow N$ は 4 つのルールによって定義されます。

1. $x \Rightarrow x$;
2. $M \Rightarrow M'$の場合は$\lambda x.\, M \Rightarrow \lambda x.\, M'$。
3. $M \Rightarrow M'$ および $N \Rightarrow N'$ の場合は、$M N \Rightarrow M' N'$。
4. $M \Rightarrow M'$ と $N \Rightarrow N'$ の場合は、$(\lambda x.\, M) N \Rightarrow M'[N'/x]$。

したがって、$M \Rightarrow N$ は、$M$ のリデックスのセットを一度に契約し、$M \Rightarrow M$ を契約します。 *完全な開発* $M^*$ は、それらすべてを契約します。
$$ x^* = x, \quad (\lambda x.\, M)^* = \lambda x.\, M^*, \quad ((\lambda x.\, M) N)^* = M^*[N^*/x], \quad (M N)^* = M^* N^* \text{ otherwise}. $$ {#eq:lcalc-開発}

::: figure fig:lcalc-diamond {fig=f5-lcalc-diamond width=1.0}
左: 外側のステップが内側の Redex をコピーするため、両側の 1 つの β ステップはダイヤモンドを閉じません。中央: 三角形、$M \Rightarrow N$ は $N \Rightarrow M^*$ を意味します。右: $\Rightarrow$ のひし形は、2 つの縮小によってまたがる長方形を並べて配置します。
:::

::: proof
1. *$\to_\beta \subseteq\, \Rightarrow\, \subseteq \twoheadrightarrow_\beta$.* 並列ステップは、最も内側から順にその redex を次々に縮小します。したがって、$\twoheadrightarrow_\beta$ は $\Rightarrow$ の帰納的かつ推移的な閉包です。
2. *$M \Rightarrow M'$ と $N \Rightarrow N'$ の場合、$M[N/x] \Rightarrow M'[N'/x]$。* $M \Rightarrow M'$ の導出に関する帰納法により。機能する唯一のケースは、ルール 4、$M = (\lambda y.\, P) Q$ および $M' = P'[Q'/y]$ です。帰納法により、$P[N/x] \Rightarrow P'[N'/x]$ と $Q[N/x] \Rightarrow Q'[N'/x]$ となるため、ルール 4 は $M[N/x] \Rightarrow P'[N'/x]\, [\, Q'[N'/x]/y \,]$ になります。 @prop:lcalc-substitutionによる$M'[N'/x]$です。
3. *三角形: $M \Rightarrow N$ の場合、$N \Rightarrow M^*$。* $M$ の帰納法により。 Redex $M = (\lambda x.\, P) Q$ の場合は、$N = (\lambda x.\, P') Q'$ または $N = P'[Q'/x]$、$P \Rightarrow P'$ および $Q \Rightarrow Q'$ のいずれかです。誘導による $P' \Rightarrow P^*$ および $Q' \Rightarrow Q^*$。最初のケースでは、ルール 4 によって $N \Rightarrow P^*[Q^*/x] = M^*$ が与えられ、2 番目のステップでは 2 によって与えられます。他のケースは直接的なものです。
4. *タイリング* ステップ 3 により、$M$ からの 2 つの並列ステップが $M^*$ で合流します。 $M = A_0 \Rightarrow A_1 \Rightarrow \dots \Rightarrow A_m = N_1$ と $M = B_0 \Rightarrow \dots \Rightarrow B_n = N_2$ が与えられた場合、@fig:lcalc-diamond の長方形を $m n$ のひし形で埋めます。その遠隅の $P$ は $N_1$ と $N_2$ から到達し、ステップ 1 で定理が得られます。
:::

::: theorem thm:lcalc-unique-normal-form (Consequences of confluence) {lean="none: the proof needs the Church-Rosser theorem, which this library has not stated yet"}
1. $M =_\beta N$ の場合、$M$ と $N$ には共通のリダクションがあり、一部の $P$ では $M \twoheadrightarrow_\beta P$ と $N \twoheadrightarrow_\beta P$ になります。
2. 項には、α 相当までの β 正規形が最大 1 つあります。
3. $M =_\beta N$ と $N$ が β 正規形の場合は、$M \twoheadrightarrow_\beta N$ になります。
4. 2 つの異なる β 正規形は β 変換できません。
:::

::: proof
1. $M =_\beta N$ は、いずれかの方向の単一ステップのチェーン $M = M_0, \dots, M_k = N$ です。 $k$ の帰納により、$M$ と $M_{k - 1}$ に共通のリダクション $P$ を持たせます。 $M_{k - 1} \to_\beta M_k$ の場合、@thm:lcalc-church-rosser は $P$ および $M_k$ に結合します。もう 1 つのケースは直接的なものです。
2. $M$ の 2 つの正規形には共通の還元があり、正規形はそれ自体にのみ還元されます。
3. パート 1 では、$N$ が正常であるため、$M$ と $N$ は共通の削減 $P$ と $P = N$ を持ちます。
4. パート2と同様、パート1による。
:::

パート 4 では、計算に一貫性を持たせます ($\lambda x y.\, x \ne_\beta \lambda x y.\, y$)。パート 3 では、β が数値に等しい項はそれに帰着すると述べています。

## 標準化

Confluence は、すべてのリダクションが正規形を見つけるとは言いません。$(\lambda x.\, y)\, \Omega$ では、適用順序は決して見つかりません。常に有効な戦略は 1 つだけです。

::: theorem thm:lcalc-standardization (Standardization and normalization) {lean="none: the proof is long and is left to a later pass"}
$M$ が β 正規形 $N$ を持つ場合、正規順序は有限ステップで $M$ から $N$ に到達します。
:::

::: proof
スケッチ。以前に契約された redex の左側にある redex の残差を契約するステップがない場合、削減は *標準* です。カリーとフェイズの標準化定理により、$M \twoheadrightarrow_\beta N$ の場合、標準縮小は $M$ から $N$ [@curry1958] になります。 $N$ を通常とし、$R$ を $M$ の最も左端の外側の Redex とします。最初のステップが別の redex を契約した場合、後のステップは $R$ の残りを契約できず、残りますが、$N$ には redex がありません。同じことが後の各ステップにも当てはまります。したがって、標準の削減は通常の注文の削減になります。
:::

したがって、正規順序は、用語が正規形になった時点で停止します。 @sec:lcalc-equivalenceを数字でコード化した検索です。通常の順序では削減されない引数がコピーされるため、代償として速度が低下します。

::: check chk:lcalc-church-rosser
1. $(\lambda x.\, x x)((\lambda y.\, y) z)$ の完全な展開を与え、@fig:lcalc-reduction-graph の各項が 1 つの並列ステップでそれに到達することを確認します。
2. @thm:lcalc-unique-normal-form のパート 2 が合流せずに失敗するのはなぜですか? 4 つのオブジェクトを含む小さな抽象的な例を示します。
:::
