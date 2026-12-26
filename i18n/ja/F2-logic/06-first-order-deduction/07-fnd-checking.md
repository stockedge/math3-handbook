---
title: 一次導関数のチェック
---

@sec:pnd-checking のチェッカーは 1 次微分まで拡張されます。接続詞のルールを変更する必要はありません。新しいルールには、式に関する 2 つのテストが必要です。1 つはインスタンス $\varphi[t/x]$ に対するテスト、もう 1 つは方程式による書き換えに対するテストです。また、固有変数条件には、各前提の公開仮定に対するテストが必要です。

## テキスト形式

パッケージexamples/F2/ndは、第5章のパッケージexamples/F2/folの式を使用して、第3章の形式で一階微分を読み取ります。新しいルール名は、`allI`、`allE`、`exI`、`exE`、`eqI`、および`eqE`です。ルール `exE` は、その 2 番目の前提条件 $\varphi$ に対してラベルを 1 つ取り、他の新しいルールはラベルを取りません。 @fig:fnd-opening の導出は次のとおりです。

```text
(impI 1 {∀x (P(x) ∧ Q(x)) → ∀x P(x)} (allI {∀x P(x)} (andE1 {P(x)}
    (allE {P(x) ∧ Q(x)} (hyp 1 {∀x (P(x) ∧ Q(x))})))))
```

${\forall}\mathrm{E}$ のステップは、その用語に $t$ という名前を付けません。チェッカーがそれを見つけます。 $\varphi$、$x$、$\psi$ が与えられると、関数 `Instance` は $\varphi$ と $\psi$ を一緒に歩きます。 $\varphi$ に $x$ の自由出現がある場合、同じ場所にある $\psi$ の部分は $t$ でなければならず、これらの部分はすべて等しい必要があります。それ以外の場合は、2 つの式が一致する必要があります。最後に、`Instance` は、$t$ が $\varphi$ (@def:fol-substitutable) の $x$ の代わりに使用可能であることをテストします。 $x$ が $\varphi$ で空いていない場合、$\psi$ は $\varphi$ でなければならず、任意の用語で問題ありません。 ${=}\mathrm{E}$ のステップには、その式 $\varphi$ という名前もありません。関数 `Rewrites` は、$t$ のいくつかの出現が $u$ に置き換えられたときに結論が 2 番目の前提から得られることをテストします。また、$t$ または $u$ の変数の量化子の範囲内に置換された出現がないこともテストします。このような一連の出現により、$\varphi$ が得られます。置換された場所に新しい変数を配置します。

## 固有変数テスト

${\forall}\mathrm{I}$ または ${\exists}\mathrm{E}$ のステップの条件は、前提条件の開いた仮定に関係します。仮定リーフは、$S$ がリーフの下のリーフからルートへのパス上にあるときに、ステップ $S$ の前提で開いています。ステップがリーフを排出する場合、$S$ もそのステップの上になければなりません。チェッカーは、@alg:pnd-check のようにルートから進み、有効な条件のスタックを保持します。スコープ内の各ラベルは、スタックを排出す​​るステップでのスタックの高さを記録します。リーフでは、この高さを超える条件は、まさにリーフとそれを排出するステップの間のステップの条件です。

::: algorithm alg:fnd-eigenvariable (一階微分を確認する)
入力: ノードのツリー $D$。出力: 未解決の仮定のリスト、またはエラー。

1. 空のスコープと空のスタック $C$ を使用した walk$(D)$。ウォークが収集する未解決の仮定のリストを返します
2. ラベル $n$ を持つ $\gamma$ という仮定で、$n$ が式 $\gamma$ と高さ $h$ のスコープ内にある場合は $k = h$ とし、そうでない場合は $k = 0$ とします。高さ $k$ を超える $C$ の各 $(R, x)$: $x$ が $\gamma$ でフリーの場合、フォルト
3. $x$ の ${\forall}\mathrm{I}$ のステップで: $(\forall\mathrm{I}, x)$ を押し、敷地内を歩き、ポップします。
4. $x$ 上の ${\exists}\mathrm{E}$ のステップで、結論 $\psi$ とラベル $n$ を持ちます。$x$ が $\psi$ で空いている場合は、障害です。最初の前提を歩きます。 $(\exists\mathrm{E}, x)$ を押して、高さ $|C|$ の $\varphi$ の範囲内で $n$ を使用して 2 番目の敷地を歩き、ポップします。
5. 別のステップで、${\forall}\mathrm{E}$ に対して `Instance`、${=}\mathrm{E}$ に対して ${\exists}\mathrm{I}$ と `Rewrites` を使用して、@alg:pnd-check と同様にルールをテストします。 $|C|$の高さにあるスコープに放電ルールのラベルを付けて敷地内を歩きます。
:::

ステップ 4 では、${\exists}\mathrm{E}$ のラベルがそれ自体の条件の後にスコープに入ります。そのため、テストは、$x$ が空いている可能性がある、放出された仮定 $\varphi$ をスキップします。プログラムでは、`test` はステップ 2 で、`with` は条件をプッシュし、前提をたどってポップします。

```go file=examples/F2/nd/focheck.go region=fcheck
var conds []condition
// test checks the open assumption f against the conditions that came into force after the first k
test := func(f *fol.Formula, k int) error {
    for _, c := range conds[k:] {
        if f.IsFree(c.x) {
            return fmt.Errorf("nd: %s on %s breaks the eigenvariable condition: %s is free in the open "+
                "assumption %s", c.rule, c.x, c.x, f)
        }
    }
    return nil
}
```

新しいルールのケースは次のとおりです。各コメントにはルールが記載されており、${\forall}\mathrm{E}$、${\exists}\mathrm{I}$、${=}\mathrm{E}$ の条件は `Instance` と `Rewrites` の中にあります。

```go file=examples/F2/nd/focheck.go region=quantifiers
case "allI": // ∀x φ from φ; x is not free in an open assumption of the premise
    if c.Kind != fol.All || !fol.Equal(c.A, s[0]) {
        return bad()
    }
    return with(d.Sub[0], "allI", c.Var, 0, nil)
case "allE": // φ[t/x] from ∀x φ, for a term t substitutable for x in φ
    if s[0].Kind != fol.All {
        return bad()
    }
    if _, ok := Instance(s[0].A, s[0].Var, c); !ok {
        return bad()
    }
case "exI": // ∃x φ from φ[t/x], for a term t substitutable for x in φ
    if c.Kind != fol.Ex {
        return bad()
    }
    if _, ok := Instance(c.A, c.Var, s[0]); !ok {
        return bad()
    }
case "exE": // ψ from ∃x φ and a derivation of ψ from [φ]; x is not free in ψ nor in another open assumption
    if s[0].Kind != fol.Ex || !fol.Equal(s[1], c) {
        return bad()
    }
    x := s[0].Var
    if c.IsFree(x) {
        return fmt.Errorf("nd: exE on %s breaks the eigenvariable condition: %s is free in the "+
            "conclusion %s", x, x, d.Concl)
    }
    if err := walk(d.Sub[0]); err != nil {
        return err
    }
    return with(d.Sub[1], "exE", x, d.Labels[0], s[0].A)
case "eqI": // t = t
    if c.Kind != fol.Eq || !fol.EqualTerms(c.Args[0], c.Args[1]) {
        return bad()
    }
case "eqE": // φ[u/x] from t = u and φ[t/x]
    if s[0].Kind != fol.Eq || !Rewrites(s[1], c, s[0].Args[0], s[0].Args[1]) {
        return bad()
    }
```

@fig:fnd-faulty-forall の導出に問題がある場合、チェッカーはリーフ $P(x)$ で停止します。そのラベル 1 は、内側の ${\forall}\mathrm{I}$ の下の高さ 1 でスコープに入り、メッセージは次のようになります。

```text
nd: allI on x breaks the eigenvariable condition: x is free in the open assumption P(x)
```

::: proposition prop:fnd-check (チェッカーは正しい)
@alg:fnd-eigenvariable は、$D$ が 1 次導関数である場合に、ツリー $D$ を受け入れ、その後、$D$ の開いた仮定を返します。 $D$ の式の合計長を $n$ とし、リーフからルートまでの経路上の ${\forall}\mathrm{I}$ と ${\exists}\mathrm{E}$ の最大ステップ数を $q$ とします。 $D$ に ${=}\mathrm{E}$ のステップがない場合、アルゴリズムは定数 $c$ に対して最大 $c \cdot n (1 + q)$ ステップを実行します。 ${=}\mathrm{E}$ のステップは、最大で $c$ 倍の数式の長さの積を加算します。
:::

::: proof
ルールのテストは @def:fnd-forall-rules、@def:fnd-exists-rules、および @def:fnd-equality-rules のテストであり、スコープは @prop:pnd-check と同様に機能します。条件は、ウォーク上の帰納法により、ルートから現在のノードまでの経路上のステップの条件を順番にスタックに保持します。スコープ内のラベルには、そのラベルを取得したステップの下にあるステップの数が記録されます。したがって、リーフでは、記録された高さを超える条件、または $D$ で開いているリーフのすべての条件が、リーフが開いている前提のステップの条件になります。ステップ 2 ではそれぞれをテストし、ステップ 4 では ${\exists}\mathrm{E}$ の結論をテストします。

コストとしては、各ノードが 1 回アクセスされます。ルールのテストでは、そのステップで式を比較します。 `Instance` および他のルールのテストでの比較は、式の各部分が 1 回比較されるため、式の長さは線形です。 `Rewrites` では、式の各場所が $t$ と比較され、積が得られます。リーフ $\gamma$ では、ステップ 2 で最大 $q$ 条件がテストされ、それぞれの条件は $\gamma$ の長さで時間的に線形になります。
:::

この章の導出では、$q$ は最大 2 であり、テストは安価です。 $q$ が大きい導出には量化子ステップの長いチェーンがあり、テストではステップごとに各リーフを 1 回読み取ります。

::: check chk:fnd-checking
1. @prop:fnd-exchangeの導出をテキスト形式で記述します。
2. チェッカーはどのノードでどのメッセージを使用して @ex:fnd-exists-faulty のツリーを拒否しますか?
3. `Instance` は、$\varphi = P(x)$、$\psi = P(y)$、および $\varphi = R(x, x)$、$\psi = R(c, y)$ に対して何を返しますか?
:::
