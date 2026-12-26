---
title: 「レベル表現」
---

`List` のような宣言は、すべてのユニバースで一度に機能する必要があります。 Lean はレベル変数 `List.{u} : Type u → Type u` を与え、そのような変数の式を使用して型のユニバースを計算します。このセクションでは、式を定義し、そのユニバースに Π 型を入れるルールを与え、変数のすべての値に対して 1 つの式が最大で別の式であるかどうかを決定します。

## レベルとimax

::: definition def:univ-level (レベル表現)
**レベル式**は文法の用語です
$$ l ::= 0 \mid u \mid l + 1 \mid \max\,l\,l \mid \mathrm{imax}\,l\,l, $$
ここで、$u$ の範囲はレベル変数です。数字 $n$ は $0 + 1 + \cdots + 1$ を表します。評価 $\rho$ は各変数を自然数に送信し、$[\![l]\!]_\rho$ は $l$ の値であり、$\max$ と $\mathrm{imax}$ は @def:univ-imax のように読み取られます。すべての評価が $\rho$ の場合は $[\![l]\!]_\rho \le [\![m]\!]_\rho$ と書き、$l \le m$ および $m \le l$ の場合は $l \equiv m$ と書きます。
:::

::: lean def:univ-level
:::

Lean は、レベル $l$ のユニバースを `Sort l` として書き込むため、`Prop` は `Sort 0` となり、`Type u` は `Sort (u + 1)` となります。 Lean の型理論では、`Sort l` と `Sort m` の 2 つの種類は、$l \equiv m$ [@carneiro2019] の場合に定義上正確に等しく、カーネルは 2 つの型を比較す​​るたびに、正規形式のレベルによってこれをテストします。新しいオペレーションは `imax` です。

::: definition def:univ-imax (アイマックス)
自然数 $a$ と $b$ について、$b = 0$ の場合は $\mathrm{imax}\,a\,b = 0$、$b \ge 1$ の場合は $\mathrm{imax}\,a\,b = \max\,a\,b$ とします。Lean型はルールによりΠ型になります
$$ \dfrac{\Gamma \vdash A : \mathrm{Sort}\,u \qquad \Gamma, x : A \vdash B : \mathrm{Sort}\,v}{\Gamma \vdash \Pi x{:}A.\,B : \mathrm{Sort}\,(\mathrm{imax}\,u\,v)}. $$
:::

::: lean def:univ-imax
:::

閉じたレベルでは、このルールは、@def:dept-pts の意味で、ソート $\mathrm{Sort}\,n$、公理 $\mathrm{Sort}\,n : \mathrm{Sort}\,(n + 1)$、およびルール $(\mathrm{Sort}\,m, \mathrm{Sort}\,n, \mathrm{Sort}\,(\mathrm{imax}\,m\,n))$ を備えた純粋な型システムです。 @fig:univ-imax は操作の表を示します。

::: figure fig:univ-imax {fig=f7-univ-imax width=1.0}
$a, b \in \{0, 1, 2, 3\}$ の $\mathrm{imax}\,a\,b$ のテーブル。列 $b = 0$ はすべてゼロで、青で描かれています。`Prop` への Π 型は命題です。他の列は $\max\,a\,b$ と一致します。右側は、3 種類のLeanとそのレベルです: $\mathrm{imax}\,1\,1 = 1$ の `ℕ → Prop`、$\mathrm{imax}\,1\,0 = 0$ の `∀ n : ℕ, n = n`、および $\mathrm{imax}\,2\,1 = 2$ の `∀ α : Type, α → α`。
:::

::: proposition prop:univ-imax-prop (imaxと提案)
すべての自然数 $a$ および $b$ の場合:

1. $b = 0$ の場合に限り、$\mathrm{imax}\,a\,b = 0$。
2. $b \ge 1$ の場合は $\mathrm{imax}\,a\,b = \max\,a\,b$、すべての場合は $\mathrm{imax}\,a\,b \le \max\,a\,b$。

したがって、Π 型は、そのコドメインが命題であるとき、まさに命題です。コドメインがタイプの場合、Π タイプはドメインとコドメインのより大きな宇宙に存在します。
:::

::: proof
$b = 0$の場合は$\mathrm{imax}\,a\,b = 0 \le \max\,a\,b$。 $b \ge 1$の場合は$\mathrm{imax}\,a\,b = \max\,a\,b \ge b \ge 1$。これにより両方の部分が得られます。 $A : \mathrm{Sort}\,u$ および $B : \mathrm{Sort}\,v$ の Π タイプの場合、パート 1 では $v = 0$ のときに $\mathrm{imax}\,u\,v = 0$ と正確に示され、パート 2 では $v \ge 1$ のときにレベル $\max\,u\,v$ が示されます。
:::

::: lean prop:univ-imax-prop
:::

## 制約の決定

Lean が宣言をチェックすると、レベル間の制約が満たされます。定義では、本体のユニバースが宣言されたものであることが要求され、`Sort l` と $l \ge 1$ の帰納型のコンストラクターでは、各引数のユニバースが最大 $l$ であることが要求されます。このような制約は、変数のすべての値に対して適用されなければなりません。変数の範囲は無限に多くの値に及びますが、次の結果ではチェックが有限数のケースに減ります。

::: algorithm alg:univ-levels (レベル表現の比較)
入力: 変数 $u_1, \dots, u_n$ のレベル式 $l$ および $m$。出力: $l \le m$ かどうか。それぞれの場合に 1 行のトレースが含まれます。

1. 変数のセット $Z$ ごとに、$Z$ の変数が 0 で、他の変数が少なくとも 1 である場合を考えます。
2. この場合、$l$ と $m$ を $\max(c, u_{i_1} + k_1, \dots, u_{i_r} + k_r)$ として書き込み、$Z$ の外側に別の $u_{i_j}$ を付けます。 $Z$ の変数は定数 0 を与え、$l + 1$ は各部分と定数に 1 を加算し、$\max$ は各変数の大きい方の部分を保持します。式 $\mathrm{imax}\,l\,m$ は、$m$ の形式が $0$ の場合は $0$、それ以外の場合は $\max\,l\,m$ です。 $u + k$ の一部に $k + 1 \ge c$ がある場合は、$c$ を削除します。
3. $l$ の $\max(c, \dots)$ と $m$ の $\max(d, \dots)$ の形式を比較してください。最初の各パーツ $u + k$ には $k' \ge k$ を持つ 2 番目のパーツ $u + k'$ が必要で、$c$ には $d \ge c$ または $k' + 1 \ge c$ を持つ 2 番目のパーツ $u + k'$ が必要です。
4. いずれの場合もステップ 3 が成功した場合は、yes を返します。
:::

::: lean alg:univ-levels
:::

::: theorem thm:univ-level-decidable (レベルの制約は決定可能)
@alg:univ-levelsは$l \le m$を決定します。したがって、レベル式間の関係 $l \le m$ と $l \equiv m$ は決定可能です。
:::

::: proof
ケース $Z$ では、ケースの各評価 $\rho$ は、式の帰納法により、ステップ 2 のフォームに式と同じ値を与えます。 $\mathrm{imax}\,l\,m$ の場合、$m$ の形式は $0$ であるか、部分 $u + k$ または定数 $c \ge 1$ を持ちます。最初のケースでは、$m$ の値は 0 ですが、他のケースでは、$u \ge 1$ であるため、少なくとも 1 になります。したがって、ステップ 2 のルールは @def:univ-imax と一致します。 $c$ を削除すると、$u + k \ge k + 1 \ge c$ 以降の値が保持されます。

ステップ 3 が成功した場合、最初のフォームの各部分は、ケースの各 $\rho$ の最大でも 2 番目のフォームの一部になるため、そこには $l \le m$ が存在します。ステップ 3 が失敗したとします。部品 $u + k$ に部品 $k' \ge k$ を持つ部品 $u + k'$ がない場合は、$u = N$ と $Z$ の外側の他の変数を 1 に設定します。最初の形式は少なくとも $N + k$ で、2 番目の形式は最大でも定数と $N + k - 1$ の大きい方、または $u$ が欠落している場合は定数です。大きい $N$ の場合、$[\![l]\!]_\rho > [\![m]\!]_\rho$ になります。 $c$ が失敗した場合は、$Z$ の外側のすべての変数を 1 に設定します。最初の形式は少なくとも $c$ で、2 番目の形式は $\max(d, 1 + k'_1, \dots) < c$ です。したがって、$l \le m$ は、$2^n$ の各ケースでステップ 3 が成功したときに正確に成立します。
:::

::: lean thm:univ-level-decidable
:::

ステップ 3 のチェックは、`examples/F7/univ` の `leq` です。

```go file=examples/F7/univ/levels.go region=univ-levels
func leq(a, b Norm) bool {
    for u, k := range a.Off {
        if k2, ok := b.Off[u]; !ok || k2 < k {
            return false
        }
    }
    if a.C == 0 || b.C >= a.C {
        return true
    }
    for _, k := range b.Off {
        if k+1 >= a.C {
            return true
        }
    }
    return false
}
```

`univ -leq "max u v" -than "imax u v"` は 4 つの訴訟と判決を出力します。 $u \ge 1$、$v = 0$ のケースは、$\max\,u\,0 = u$ および $\mathrm{imax}\,u\,0 = 0$ であるため、失敗します。

```text
u≥1 v≥1: max(u, v) ≤ max(u, v) yes
u=0 v≥1: v ≤ v yes
u≥1 v=0: u ≤ 0 no
u=0 v=0: 0 ≤ 0 yes
max u v ≤ imax u v: false
```

他の方向はいずれの場合も成功します。これは、変数を使用した @prop:univ-imax-prop のパート 2 です。 @fig:univ-constraints は、一連の制約に関するプログラムを示しています。 Lean のカーネルは、ケースに分割せずに、独自の正規形式でレベルを比較します。証明が短いため、分割を使用します。

::: figure fig:univ-constraints {fig=f7-univ-constraints width=1.0}
レベル制約と @alg:univ-levels の判定のグラフ。 $l$ から $m$ への各矢印は、$l \le m$ を尋ねます。青い矢印は、$u \le u + 1$、$\mathrm{imax}\,u\,v \le \max\,u\,v$、$1 \le \max\,1\,(u + 1)$ のすべての値に当てはまります。オレンジ色の矢印は失敗し、それぞれに失敗するケースがラベル付けされています。$\max\,u\,v \le \mathrm{imax}\,u\,v$ は $u = 1$、$v = 0$ で失敗、$2 \le \max\,1\,(u + 1)$ は $u = 0$ で失敗します。
:::

## 宇宙ポリモーフィズム

レベル変数を含む宣言は宣言のファミリーであり、レベルの選択ごとに 1 つずつ存在します。これが **ユニバース ポリモーフィズム** です。 Lean では、宣言の変数がその名前の後にリストされます (`List.{u}`、`ULift.{r, s}`)。定数を使用するとレベルが選択され、Lean はユーザーが何も書き込まない場合に統合によってレベルを見つけます。

::: proposition prop:univ-polymorphism (Instances of a polymorphic declaration) {lean="none: no kernel with level parameters is defined in Lean"}
カーネルがレベル変数 $u_1, \dots, u_n$ を持つ宣言 `c : A := t` を受け入れるようにします。あらゆるレベル式 $l_1, \dots, l_n$ の場合、$A$ および $t$ の $u_i := l_i$ を含むインスタンスも同様に受け入れられます。
:::

::: proof
$\theta$ を置換 $u_i := l_i$ とします。評価 $\rho$ の場合、$\rho'$ が $u_i$ を $[\![l_i]\!]_\rho$ に送信し、他の各変数を $\rho$ の値に送信します。レベル式の帰納法により、$[\![k\theta]\!]_\rho = [\![k]\!]_{\rho'}$。型指定ルールでは、`Sort k : Sort (k + 1)`、@def:univ-imax の Π ルール、定数のインスタンス $d.\{\vec{k}\}$、チェック $k \equiv k'$ と $k \le k'$ の 4 つの場所でレベルについて言及しています。最初の 2 つは $\theta$ で通勤しています。 $d.\{\vec{k}\}$ の型は、変数が $\vec{k}$ に置き換えられた $d$ の型であり、2 つの置換が構成されるため、$\theta$ はそれを $d.\{\vec{k}\theta\}$ の型に送信します。すべての評価に対して保持されるチェックは $\rho'$ で保持されるため、そのインスタンスは $\rho$ ごとに $\rho$ で保持されます。したがって、$\theta$ は、$t$ の導出の各ステップを同じルールのステップにマップします。
:::

宣言の変数は、用語ではなくパラメータです。Leanのタイプはレベル全体で定量化されず、`∀ u, Sort u` はタイプではありません。 Harper と Pollack は、チェッカーがそのようなパラメーターを推測し、それらの間の制約 [@harper1991] を解決する方法を示しました。

::: check chk:univ-levels
1. $\mathrm{imax}\,3\,0$、$\mathrm{imax}\,0\,3$、および $\mathrm{imax}\,u\,(v + 1)$ を計算します。
2. $\max\,u\,u \equiv u$は成り立ちますか? $\mathrm{imax}\,u\,u \equiv u$ですか？
:::
